// Package merge writes fetched nodes into the scanPort-exporter config,
// preserving unrelated keys and comments by editing the YAML node tree.
package merge

import (
	"bytes"
	"fmt"

	"gopkg.in/yaml.v3"

	"scanroster/internal/model"
)

const sectionKey = "scan_address_port"

// Options controls how fetched nodes land in the config.
type Options struct {
	Strategy string // merge (default) | replace
	Prune    bool   // merge only: remove nodes absent from sources
}

// Stats reports what changed, for logs and dry-run output.
type Stats struct {
	Added     int
	Updated   int
	Removed   int
	Unchanged int
}

// Changed reports whether anything was added, updated or removed.
func (s Stats) Changed() bool {
	return s.Added > 0 || s.Updated > 0 || s.Removed > 0
}

// Apply merges nodes into the config YAML and returns the new document.
func Apply(data []byte, nodes []model.Node, opts Options) ([]byte, Stats, error) {
	var stats Stats
	strategy := opts.Strategy
	if strategy == "" {
		strategy = "merge"
	}
	if strategy != "merge" && strategy != "replace" {
		return nil, stats, fmt.Errorf("unknown strategy %q", strategy)
	}

	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, stats, fmt.Errorf("parse target config: %w", err)
	}
	root, err := ensureRoot(&doc)
	if err != nil {
		return nil, stats, err
	}

	dedup := dedupe(nodes)
	seq, err := findOrCreateSection(root)
	if err != nil {
		return nil, stats, err
	}

	oldByIP := map[string]*yaml.Node{}
	for _, entry := range seq.Content {
		if ip := entryField(entry, "node_ip"); ip != "" {
			oldByIP[ip] = entry
		}
	}
	fetched := map[string]bool{}
	for _, n := range dedup {
		fetched[n.NodeIP] = true
	}

	var content []*yaml.Node
	if strategy == "replace" {
		// rebuild in source order, reusing old entry nodes to keep comments
		for _, n := range dedup {
			if old, ok := oldByIP[n.NodeIP]; ok {
				stats.countUpdate(old, n)
				setEntryFields(old, n)
				content = append(content, old)
			} else {
				stats.Added++
				content = append(content, entryNode(n))
			}
		}
		for _, entry := range seq.Content {
			if ip := entryField(entry, "node_ip"); !fetched[ip] {
				stats.Removed++
			}
		}
	} else {
		content = append(content, seq.Content...)
		for _, n := range dedup {
			if old, ok := oldByIP[n.NodeIP]; ok {
				stats.countUpdate(old, n)
				setEntryFields(old, n)
			} else {
				stats.Added++
				content = append(content, entryNode(n))
			}
		}
		if opts.Prune {
			kept := content[:0]
			for _, entry := range content {
				ip := entryField(entry, "node_ip")
				if ip != "" && !fetched[ip] {
					stats.Removed++
					continue
				}
				kept = append(kept, entry)
			}
			content = kept
		}
	}
	seq.Content = content

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return nil, stats, fmt.Errorf("encode target config: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, stats, fmt.Errorf("encode target config: %w", err)
	}
	return buf.Bytes(), stats, nil
}

func (s *Stats) countUpdate(old *yaml.Node, n model.Node) {
	if entryField(old, "hostname") == n.Hostname && entryField(old, "ports") == n.Ports {
		s.Unchanged++
	} else {
		s.Updated++
	}
}

// dedupe keeps first-seen order, last occurrence wins.
func dedupe(nodes []model.Node) []model.Node {
	var out []model.Node
	pos := map[string]int{}
	for _, n := range nodes {
		if n.NodeIP == "" {
			continue
		}
		if i, ok := pos[n.NodeIP]; ok {
			out[i] = n
		} else {
			pos[n.NodeIP] = len(out)
			out = append(out, n)
		}
	}
	return out
}

func ensureRoot(doc *yaml.Node) (*yaml.Node, error) {
	if doc.Kind == 0 {
		doc.Kind = yaml.DocumentNode
		doc.Content = []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}
	}
	root := doc.Content[0]
	if root.Kind == yaml.ScalarNode && root.Tag == "!!null" {
		root.Kind = yaml.MappingNode
		root.Tag = "!!map"
		root.Value = ""
	}
	if root.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("target config root must be a mapping")
	}
	return root, nil
}

func findOrCreateSection(root *yaml.Node) (*yaml.Node, error) {
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value != sectionKey {
			continue
		}
		seq := root.Content[i+1]
		if seq.Kind == yaml.ScalarNode && seq.Tag == "!!null" {
			seq.Kind = yaml.SequenceNode
			seq.Tag = "!!seq"
			seq.Value = ""
		}
		if seq.Kind != yaml.SequenceNode {
			return nil, fmt.Errorf("%s must be a list", sectionKey)
		}
		return seq, nil
	}
	seq := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	root.Content = append(root.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: sectionKey},
		seq,
	)
	return seq, nil
}

func entryField(entry *yaml.Node, key string) string {
	if entry.Kind != yaml.MappingNode {
		return ""
	}
	for i := 0; i+1 < len(entry.Content); i += 2 {
		if entry.Content[i].Value == key {
			return entry.Content[i+1].Value
		}
	}
	return ""
}

func setEntryFields(entry *yaml.Node, n model.Node) {
	setField(entry, "hostname", n.Hostname)
	setField(entry, "ports", n.Ports)
}

func setField(entry *yaml.Node, key, value string) {
	for i := 0; i+1 < len(entry.Content); i += 2 {
		if entry.Content[i].Value == key {
			v := entry.Content[i+1]
			v.Kind = yaml.ScalarNode
			v.Tag = "!!str"
			v.Value = value
			return
		}
	}
	entry.Content = append(entry.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value},
	)
}

func entryNode(n model.Node) *yaml.Node {
	entry := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	for _, kv := range [][2]string{
		{"node_ip", n.NodeIP},
		{"hostname", n.Hostname},
		{"ports", n.Ports},
	} {
		entry.Content = append(entry.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: kv[0]},
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: kv[1]},
		)
	}
	return entry
}
