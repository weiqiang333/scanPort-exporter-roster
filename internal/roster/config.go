// Package roster loads the scanroster.yml configuration that describes where
// nodes come from and how they are written into the scanPort-exporter config.
package roster

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config is the root of scanroster.yml.
type Config struct {
	Target   Target         `yaml:"target"`
	Strategy string         `yaml:"strategy"` // merge | replace
	Prune    bool           `yaml:"prune"`
	Defaults Defaults       `yaml:"defaults"`
	Sources  []SourceConfig `yaml:"sources"`
}

// Target points at the scanPort-exporter config file to maintain.
type Target struct {
	ConfigFile string `yaml:"config_file"`
	ReloadURL  string `yaml:"reload_url"`
}

// Defaults holds fallback values for nodes whose source row omits them.
type Defaults struct {
	Ports string `yaml:"ports"`
}

// SourceConfig describes one node source. Only the fields relevant to the
// chosen Type are used.
type SourceConfig struct {
	Name     string `yaml:"name"`
	Type     string `yaml:"type"` // confluence | http | file | api
	Optional bool   `yaml:"optional"`

	// http / api / confluence
	URL      string            `yaml:"url"`
	Method   string            `yaml:"method"`
	Headers  map[string]string `yaml:"headers"`
	Insecure bool              `yaml:"insecure"`

	// file
	Path string `yaml:"path"`

	// format hint: html | markdown | csv (inferred from extension/content when empty)
	Format string `yaml:"format"`

	// confluence
	Space    string `yaml:"space"`
	Title    string `yaml:"title"`
	PageID   string `yaml:"page_id"`
	Username string `yaml:"username"`
	Token    string `yaml:"token"`
	TokenEnv string `yaml:"token_env"`

	// table sources (confluence / http / file): column name matching
	Columns map[string]Match `yaml:"columns"`

	// table sources: optional row filtering and hostname cleanup
	RowFilter RowFilter    `yaml:"row_filter"`
	Hostname  HostnameRule `yaml:"hostname"`

	// api source: JSON field path matching
	ItemsPath string            `yaml:"items_path"`
	Fields    map[string]string `yaml:"fields"`
}

// Match is a column matcher: one name or a list of alternative names.
// Matching is case-insensitive and ignores surrounding whitespace.
type Match struct {
	Names []string
}

// UnmarshalYAML accepts either a scalar string or a sequence of strings.
func (m *Match) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		var s string
		if err := value.Decode(&s); err != nil {
			return err
		}
		m.Names = []string{s}
	case yaml.SequenceNode:
		var ss []string
		if err := value.Decode(&ss); err != nil {
			return err
		}
		m.Names = ss
	default:
		return fmt.Errorf("column match must be a string or a list of strings")
	}
	return nil
}

// Matches reports whether header equals any configured name after
// normalization.
func (m Match) Matches(header string) bool {
	h := normalize(header)
	for _, n := range m.Names {
		if normalize(n) == h {
			return true
		}
	}
	return false
}

func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// Load reads and validates a roster config file.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read roster config: %w", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse roster config %s: %w", path, err)
	}
	cfg.applyDefaults()
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid roster config %s: %w", path, err)
	}
	return &cfg, nil
}

func (c *Config) applyDefaults() {
	if c.Strategy == "" {
		c.Strategy = "merge"
	}
	if c.Target.ConfigFile == "" {
		c.Target.ConfigFile = "config.yml"
	}
	for i := range c.Sources {
		s := &c.Sources[i]
		if s.Name == "" {
			s.Name = fmt.Sprintf("%s-%d", s.Type, i+1)
		}
	}
}

// Validate checks the config for structural errors before any fetching starts.
func (c *Config) Validate() error {
	if c.Strategy != "merge" && c.Strategy != "replace" {
		return fmt.Errorf("strategy must be merge or replace, got %q", c.Strategy)
	}
	if len(c.Sources) == 0 {
		return fmt.Errorf("at least one source is required")
	}
	for _, s := range c.Sources {
		switch s.Type {
		case "confluence":
			if s.URL == "" {
				return fmt.Errorf("source %q: url is required", s.Name)
			}
			if s.PageID == "" && (s.Space == "" || s.Title == "") {
				return fmt.Errorf("source %q: page_id or space+title is required", s.Name)
			}
		case "http":
			if s.URL == "" {
				return fmt.Errorf("source %q: url is required", s.Name)
			}
		case "file":
			if s.Path == "" {
				return fmt.Errorf("source %q: path is required", s.Name)
			}
		case "api":
			if s.URL == "" {
				return fmt.Errorf("source %q: url is required", s.Name)
			}
			if s.Fields["node_ip"] == "" {
				return fmt.Errorf("source %q: fields.node_ip is required", s.Name)
			}
		default:
			return fmt.Errorf("source %q: unknown type %q (want confluence, http, file or api)", s.Name, s.Type)
		}
		if s.Type != "api" && s.Columns["node_ip"].Names == nil {
			return fmt.Errorf("source %q: columns.node_ip is required", s.Name)
		}
	}
	return nil
}
