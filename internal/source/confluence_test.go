package source

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"scanroster/internal/model"
	"scanroster/internal/roster"
)

// confluenceStub mimics the two REST endpoints the SDK calls.
func confluenceStub(t *testing.T, wantAuth string) *httptest.Server {
	t.Helper()
	storage, _ := json.Marshal(map[string]any{
		"body": map[string]any{
			"storage": map[string]string{"value": htmlPage, "representation": "storage"},
		},
		"id": "12345", "type": "page", "title": "节点清单",
	})
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != wantAuth {
			t.Errorf("Authorization = %q, want %q", got, wantAuth)
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/content/"):
			q := r.URL.Query()
			if q.Get("title") != "节点清单" || q.Get("spaceKey") != "OPS" {
				t.Errorf("query = %v, want title=节点清单 spaceKey=OPS", q)
			}
			if q.Get("expand") != "body.storage" {
				t.Errorf("expand = %q, want body.storage", q.Get("expand"))
			}
			w.Write([]byte(`{"results": [` + string(storage) + `], "size": 1}`))
		case strings.HasSuffix(r.URL.Path, "/content/12345"):
			w.Write(storage)
		default:
			http.Error(w, "unexpected path "+r.URL.Path, http.StatusNotFound)
		}
	}))
}

func confluenceConfig(url string) roster.SourceConfig {
	return roster.SourceConfig{
		Name:     "wiki",
		Type:     "confluence",
		URL:      url,
		Space:    "OPS",
		Title:    "节点清单",
		Username: "admin",
		Token:    "secret",
		Columns: map[string]roster.Match{
			"node_ip":  {Names: []string{"IP地址"}},
			"hostname": {Names: []string{"主机名"}},
			"ports":    {Names: []string{"端口列表"}},
		},
	}
}

func TestConfluenceSourceSearchesPageAndExtractsTable(t *testing.T) {
	wantAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("admin:secret"))
	srv := confluenceStub(t, wantAuth)
	defer srv.Close()

	src, err := New(confluenceConfig(srv.URL), roster.Defaults{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	nodes, err := src.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	want := []model.Node{
		{NodeIP: "172.16.0.1", Hostname: "web-1", Ports: "80,443"},
		{NodeIP: "172.16.0.2", Hostname: "web-2", Ports: "80"},
	}
	if !reflect.DeepEqual(nodes, want) {
		t.Errorf("nodes = %+v, want %+v", nodes, want)
	}
}

func TestConfluenceSourcePageIDWithTokenEnvPAT(t *testing.T) {
	t.Setenv("SCANROSTER_TEST_TOKEN", "pat-123")
	srv := confluenceStub(t, "Bearer pat-123")
	defer srv.Close()

	cfg := confluenceConfig(srv.URL)
	cfg.PageID = "12345"
	cfg.Username = ""
	cfg.Token = ""
	cfg.TokenEnv = "SCANROSTER_TEST_TOKEN"
	src, err := New(cfg, roster.Defaults{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	nodes, err := src.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(nodes) != 2 {
		t.Errorf("got %d nodes, want 2", len(nodes))
	}
}

func TestConfluenceSourceFailsWhenPageNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"results": [], "size": 0}`))
	}))
	defer srv.Close()

	src, err := New(confluenceConfig(srv.URL), roster.Defaults{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := src.Fetch(context.Background()); err == nil {
		t.Fatal("Fetch should fail when no page matches")
	}
}
