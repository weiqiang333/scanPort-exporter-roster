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

const htmlPage = `<!DOCTYPE html>
<html><body>
<h1>节点清单</h1>
<table>
<tr><th>IP地址</th><th>主机名</th><th>端口列表</th></tr>
<tr><td>172.16.0.1</td><td>web-1</td><td>80,443</td></tr>
<tr><td>172.16.0.2</td><td>web-2</td><td>80</td></tr>
</table>
</body></html>`

func httpConfig(url string) roster.SourceConfig {
	return roster.SourceConfig{
		Name: "wiki-page",
		Type: "http",
		URL:  url,
		Columns: map[string]roster.Match{
			"node_ip":  {Names: []string{"IP地址"}},
			"hostname": {Names: []string{"主机名"}},
			"ports":    {Names: []string{"端口列表"}},
		},
	}
}

func TestHTTPSourceExtractsNodesFromHTMLPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(htmlPage))
	}))
	defer srv.Close()

	src, err := New(httpConfig(srv.URL), roster.Defaults{})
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

func TestHTTPSourceRespectsFormatHintForMarkdown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("| ip | hostname | ports |\n| --- | --- | --- |\n| 10.1.1.1 | app-1 | 8080 |\n"))
	}))
	defer srv.Close()

	cfg := httpConfig(srv.URL)
	cfg.Format = "markdown"
	cfg.Columns = map[string]roster.Match{
		"node_ip":  {Names: []string{"ip"}},
		"hostname": {Names: []string{"hostname"}},
		"ports":    {Names: []string{"ports"}},
	}
	src, err := New(cfg, roster.Defaults{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	nodes, err := src.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	want := []model.Node{{NodeIP: "10.1.1.1", Hostname: "app-1", Ports: "8080"}}
	if !reflect.DeepEqual(nodes, want) {
		t.Errorf("nodes = %+v, want %+v", nodes, want)
	}
}

func TestHTTPSourceSendsConfiguredHeaders(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Write([]byte(htmlPage))
	}))
	defer srv.Close()

	cfg := httpConfig(srv.URL)
	cfg.Headers = map[string]string{"Authorization": "Bearer secret"}
	src, err := New(cfg, roster.Defaults{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := src.Fetch(context.Background()); err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if gotAuth != "Bearer secret" {
		t.Errorf("Authorization header = %q, want %q", gotAuth, "Bearer secret")
	}
}

func TestHTTPSourceFailsOnNon200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()

	src, err := New(httpConfig(srv.URL), roster.Defaults{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := src.Fetch(context.Background()); err == nil {
		t.Fatal("Fetch should fail on HTTP 500")
	}
}
