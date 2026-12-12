package source

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"

	"scanroster/internal/model"
	"scanroster/internal/roster"
)

// httpSource fetches a document over HTTP and extracts nodes from its tables.
type httpSource struct {
	cfg      roster.SourceConfig
	defaults roster.Defaults
	client   *http.Client
}

func newHTTPSource(cfg roster.SourceConfig, defaults roster.Defaults) (Source, error) {
	return &httpSource{cfg: cfg, defaults: defaults, client: httpClient(cfg.Insecure)}, nil
}

func (s *httpSource) Name() string { return s.cfg.Name }

func (s *httpSource) Fetch(ctx context.Context) ([]model.Node, error) {
	body, contentType, err := httpFetch(ctx, s.client, s.cfg.Method, s.cfg.URL, s.cfg.Headers)
	if err != nil {
		return nil, fmt.Errorf("source %q: %w", s.cfg.Name, err)
	}
	format := s.cfg.Format
	if format == "" {
		format, err = detectFormat(contentType, body)
		if err != nil {
			return nil, fmt.Errorf("source %q: %w", s.cfg.Name, err)
		}
	}
	tables, err := parseByFormat(format, body)
	if err != nil {
		return nil, fmt.Errorf("source %q: %w", s.cfg.Name, err)
	}
	nodes, err := nodesFromTablesWithRules(tables, s.cfg, s.defaults)
	if err != nil {
		return nil, fmt.Errorf("source %q: %w", s.cfg.Name, err)
	}
	return nodes, nil
}

// detectFormat guesses the document format from Content-Type, then content.
func detectFormat(contentType string, body []byte) (string, error) {
	ct := strings.ToLower(contentType)
	switch {
	case strings.Contains(ct, "html"):
		return "html", nil
	case strings.Contains(ct, "markdown"):
		return "markdown", nil
	case strings.Contains(ct, "csv"):
		return "csv", nil
	}
	if bytes.Contains(bytes.ToLower(body), []byte("<table")) {
		return "html", nil
	}
	if len(parseMarkdownTables(string(body))) > 0 {
		return "markdown", nil
	}
	return "", fmt.Errorf("cannot detect document format, set format explicitly")
}
