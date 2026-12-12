// Package source fetches nodes from configured origins (wiki pages, files,
// APIs) and normalizes them into model.Node values.
package source

import (
	"context"
	"fmt"

	"scanroster/internal/model"
	"scanroster/internal/roster"
)

// Source is the public boundary every origin implements: fetch normalized
// nodes or fail with a descriptive error.
type Source interface {
	Name() string
	Fetch(ctx context.Context) ([]model.Node, error)
}

// New builds a Source from its roster configuration.
func New(cfg roster.SourceConfig, defaults roster.Defaults) (Source, error) {
	switch cfg.Type {
	case "file":
		return newFileSource(cfg, defaults)
	case "http":
		return newHTTPSource(cfg, defaults)
	case "api":
		return newAPISource(cfg, defaults)
	case "confluence":
		return newConfluenceSource(cfg, defaults)
	default:
		return nil, fmt.Errorf("source %q: unsupported type %q", cfg.Name, cfg.Type)
	}
}
