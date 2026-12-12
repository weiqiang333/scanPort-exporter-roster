package source

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"scanroster/internal/model"
	"scanroster/internal/roster"
)

// fileSource reads nodes from a local CSV, Markdown or HTML file.
type fileSource struct {
	cfg      roster.SourceConfig
	defaults roster.Defaults
	format   string
}

func newFileSource(cfg roster.SourceConfig, defaults roster.Defaults) (Source, error) {
	format := strings.ToLower(cfg.Format)
	if format == "" {
		switch strings.ToLower(filepath.Ext(cfg.Path)) {
		case ".csv":
			format = "csv"
		case ".md", ".markdown":
			format = "markdown"
		case ".html", ".htm":
			format = "html"
		default:
			return nil, fmt.Errorf("source %q: cannot infer format from %q, set format to csv, markdown or html", cfg.Name, cfg.Path)
		}
	}
	switch format {
	case "csv", "markdown", "html":
	default:
		return nil, fmt.Errorf("source %q: unsupported format %q", cfg.Name, format)
	}
	return &fileSource{cfg: cfg, defaults: defaults, format: format}, nil
}

func (s *fileSource) Name() string { return s.cfg.Name }

func (s *fileSource) Fetch(_ context.Context) ([]model.Node, error) {
	data, err := os.ReadFile(s.cfg.Path)
	if err != nil {
		return nil, fmt.Errorf("source %q: %w", s.cfg.Name, err)
	}
	tables, err := parseByFormat(s.format, data)
	if err != nil {
		return nil, fmt.Errorf("source %q: %w", s.cfg.Name, err)
	}
	nodes, err := nodesFromTablesWithRules(tables, s.cfg, s.defaults)
	if err != nil {
		return nil, fmt.Errorf("source %q: %w", s.cfg.Name, err)
	}
	return nodes, nil
}

// parseByFormat dispatches raw content to the matching table parser.
func parseByFormat(format string, data []byte) ([]table, error) {
	switch format {
	case "csv":
		return parseCSVTables(data)
	case "markdown":
		return parseMarkdownTables(string(data)), nil
	case "html":
		return parseHTMLTables(string(data))
	default:
		return nil, fmt.Errorf("unsupported format %q", format)
	}
}
