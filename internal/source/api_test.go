package source

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"scanroster/internal/model"
	"scanroster/internal/roster"
)

const apiPayload = `{
  "code": 0,
  "data": {
    "items": [
      {"addr": "192.168.10.1", "meta": {"name": "es-1"}, "port_list": [9200, 9300]},
      {"addr": "192.168.10.2", "meta": {"name": "es-2"}, "port_list": "9200"},
      {"addr": "", "meta": {"name": "ghost"}, "port_list": "9200"}
    ]
  }
}`

func apiConfig(url string) roster.SourceConfig {
	return roster.SourceConfig{
		Name:      "cmdb",
		Type:      "api",
		URL:       url,
		ItemsPath: "data.items",
		Fields: map[string]string{
			"node_ip":  "addr",
			"hostname": "meta.name",
			"ports":    "port_list",
		},
	}
}

func TestAPISourceMapsConfiguredFieldPaths(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(apiPayload))
	}))
	defer srv.Close()

	src, err := New(apiConfig(srv.URL), roster.Defaults{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	nodes, err := src.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	want := []model.Node{
		{NodeIP: "192.168.10.1", Hostname: "es-1", Ports: "9200,9300"},
		{NodeIP: "192.168.10.2", Hostname: "es-2", Ports: "9200"},
	}
	if !reflect.DeepEqual(nodes, want) {
		t.Errorf("nodes = %+v, want %+v", nodes, want)
	}
}

func TestAPISourceRootArrayAndDefaults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"ip": "10.2.0.1"}, {"ip": "10.2.0.2", "host": "n2", "ports": "22"}]`))
	}))
	defer srv.Close()

	cfg := apiConfig(srv.URL)
	cfg.ItemsPath = ""
	cfg.Fields = map[string]string{"node_ip": "ip", "hostname": "host", "ports": "ports"}
	src, err := New(cfg, roster.Defaults{Ports: "22,80"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	nodes, err := src.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	want := []model.Node{
		{NodeIP: "10.2.0.1", Hostname: "10.2.0.1", Ports: "22,80"},
		{NodeIP: "10.2.0.2", Hostname: "n2", Ports: "22"},
	}
	if !reflect.DeepEqual(nodes, want) {
		t.Errorf("nodes = %+v, want %+v", nodes, want)
	}
}

func TestAPISourceFailsWhenItemsPathNotAnArray(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data": {"items": {"oops": true}}}`))
	}))
	defer srv.Close()

	src, err := New(apiConfig(srv.URL), roster.Defaults{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := src.Fetch(context.Background()); err == nil {
		t.Fatal("Fetch should fail when items_path does not resolve to an array")
	}
}

func TestAPISourceFailsOnInvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`not json`))
	}))
	defer srv.Close()

	src, err := New(apiConfig(srv.URL), roster.Defaults{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := src.Fetch(context.Background()); err == nil {
		t.Fatal("Fetch should fail on invalid JSON")
	}
}
