package source

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	confluence "github.com/virtomize/confluence-go-api"

	"scanroster/internal/model"
	"scanroster/internal/roster"
)

// confluenceSource reads a Confluence page through the Virtomize SDK and
// extracts nodes from the tables in its storage-format body.
type confluenceSource struct {
	cfg      roster.SourceConfig
	defaults roster.Defaults
	token    string
	client   *http.Client
}

func newConfluenceSource(cfg roster.SourceConfig, defaults roster.Defaults) (Source, error) {
	token := cfg.Token
	if cfg.TokenEnv != "" {
		token = os.Getenv(cfg.TokenEnv)
		if token == "" {
			return nil, fmt.Errorf("source %q: environment variable %s is empty", cfg.Name, cfg.TokenEnv)
		}
	}
	return &confluenceSource{cfg: cfg, defaults: defaults, token: token, client: httpClient(cfg.Insecure)}, nil
}

func (s *confluenceSource) Name() string { return s.cfg.Name }

func (s *confluenceSource) Fetch(_ context.Context) ([]model.Node, error) {
	api, err := confluence.NewAPI(restBase(s.cfg.URL), s.cfg.Username, s.token)
	if err != nil {
		return nil, fmt.Errorf("source %q: %w", s.cfg.Name, err)
	}
	api.Client = s.client

	storage, err := s.pageStorage(api)
	if err != nil {
		return nil, fmt.Errorf("source %q: %w", s.cfg.Name, err)
	}
	tables, err := parseHTMLTables(storage)
	if err != nil {
		return nil, fmt.Errorf("source %q: %w", s.cfg.Name, err)
	}
	nodes, err := nodesFromTablesWithRules(tables, s.cfg, s.defaults)
	if err != nil {
		return nil, fmt.Errorf("source %q: %w", s.cfg.Name, err)
	}
	return nodes, nil
}

func (s *confluenceSource) pageStorage(api *confluence.API) (string, error) {
	query := confluence.ContentQuery{Expand: []string{"body.storage"}}
	if s.cfg.PageID != "" {
		page, err := api.GetContentByID(s.cfg.PageID, query)
		if err != nil {
			return "", err
		}
		return page.Body.Storage.Value, nil
	}
	query.SpaceKey = s.cfg.Space
	query.Title = s.cfg.Title
	query.Type = "page"
	res, err := api.GetContent(query)
	if err != nil {
		return "", err
	}
	if len(res.Results) == 0 {
		return "", fmt.Errorf("no page found with title %q in space %q", s.cfg.Title, s.cfg.Space)
	}
	return res.Results[0].Body.Storage.Value, nil
}

// restBase normalizes a Confluence base URL to its REST API root.
func restBase(raw string) string {
	u := strings.TrimRight(raw, "/")
	if strings.HasSuffix(u, "/rest/api") {
		return u
	}
	return u + "/rest/api"
}
