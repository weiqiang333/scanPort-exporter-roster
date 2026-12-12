package source

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"scanroster/internal/model"
	"scanroster/internal/roster"
)

// apiSource fetches nodes from a JSON API using configurable field paths.
type apiSource struct {
	cfg      roster.SourceConfig
	defaults roster.Defaults
	client   *http.Client
}

func newAPISource(cfg roster.SourceConfig, defaults roster.Defaults) (Source, error) {
	return &apiSource{cfg: cfg, defaults: defaults, client: httpClient(cfg.Insecure)}, nil
}

func (s *apiSource) Name() string { return s.cfg.Name }

func (s *apiSource) Fetch(ctx context.Context) ([]model.Node, error) {
	body, _, err := httpFetch(ctx, s.client, s.cfg.Method, s.cfg.URL, s.cfg.Headers)
	if err != nil {
		return nil, fmt.Errorf("source %q: %w", s.cfg.Name, err)
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var root any
	if err := dec.Decode(&root); err != nil {
		return nil, fmt.Errorf("source %q: parse json: %w", s.cfg.Name, err)
	}
	items := root
	if s.cfg.ItemsPath != "" {
		var ok bool
		items, ok = lookupPath(root, s.cfg.ItemsPath)
		if !ok {
			return nil, fmt.Errorf("source %q: items_path %q not found in response", s.cfg.Name, s.cfg.ItemsPath)
		}
	}
	arr, ok := items.([]any)
	if !ok {
		return nil, fmt.Errorf("source %q: items_path %q must resolve to an array", s.cfg.Name, s.cfg.ItemsPath)
	}
	var nodes []model.Node
	for _, item := range arr {
		ip := scalarString(pathValue(item, s.cfg.Fields["node_ip"]))
		if ip == "" {
			continue
		}
		hostname := scalarString(pathValue(item, s.cfg.Fields["hostname"]))
		if hostname == "" {
			hostname = ip
		}
		ports := scalarString(pathValue(item, s.cfg.Fields["ports"]))
		if ports == "" {
			ports = s.defaults.Ports
		}
		nodes = append(nodes, model.Node{NodeIP: ip, Hostname: hostname, Ports: ports})
	}
	return nodes, nil
}

func pathValue(item any, path string) any {
	if path == "" {
		return nil
	}
	v, _ := lookupPath(item, path)
	return v
}

// lookupPath walks a dot-separated path through maps and array indexes.
func lookupPath(v any, path string) (any, bool) {
	for _, seg := range strings.Split(path, ".") {
		switch cur := v.(type) {
		case map[string]any:
			var ok bool
			v, ok = cur[seg]
			if !ok {
				return nil, false
			}
		case []any:
			i, err := strconv.Atoi(seg)
			if err != nil || i < 0 || i >= len(cur) {
				return nil, false
			}
			v = cur[i]
		default:
			return nil, false
		}
	}
	return v, true
}

// scalarString renders a JSON value as a config-friendly string; arrays are
// joined with commas so port lists like [9200, 9300] become "9200,9300".
func scalarString(v any) string {
	switch cur := v.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(cur)
	case json.Number:
		return cur.String()
	case bool:
		return strconv.FormatBool(cur)
	case []any:
		parts := make([]string, 0, len(cur))
		for _, e := range cur {
			if s := scalarString(e); s != "" {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, ",")
	default:
		return fmt.Sprint(cur)
	}
}
