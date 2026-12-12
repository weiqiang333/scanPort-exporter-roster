package source

import (
	"context"
	"reflect"
	"testing"

	"scanroster/internal/model"
	"scanroster/internal/roster"
)

func csvConfig() roster.SourceConfig {
	return roster.SourceConfig{
		Name: "csv-nodes",
		Type: "file",
		Path: "testdata/nodes.csv",
		Columns: map[string]roster.Match{
			"node_ip":  {Names: []string{"IP地址", "IP"}},
			"hostname": {Names: []string{"主机名"}},
			"ports":    {Names: []string{"端口"}},
		},
	}
}

func TestFileSourceCSVExtractsNodesWithConfiguredColumns(t *testing.T) {
	src, err := New(csvConfig(), roster.Defaults{Ports: "9100"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	nodes, err := src.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	want := []model.Node{
		{NodeIP: "192.168.1.10", Hostname: "manager", Ports: "80,443"},
		{NodeIP: "192.168.1.11", Hostname: "worker-1", Ports: "50001-50010"},
		{NodeIP: "192.168.1.12", Hostname: "192.168.1.12", Ports: "80"},
		{NodeIP: "192.168.1.13", Hostname: "worker-2", Ports: "9100"},
	}
	if !reflect.DeepEqual(nodes, want) {
		t.Errorf("nodes = %+v, want %+v", nodes, want)
	}
}

func TestFileSourceMarkdownPicksTableMatchingColumns(t *testing.T) {
	cfg := roster.SourceConfig{
		Name: "md-nodes",
		Type: "file",
		Path: "testdata/nodes.md",
		Columns: map[string]roster.Match{
			"node_ip":  {Names: []string{"ip"}},
			"hostname": {Names: []string{"hostname"}},
			"ports":    {Names: []string{"port list", "ports"}},
		},
	}
	src, err := New(cfg, roster.Defaults{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	nodes, err := src.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	want := []model.Node{
		{NodeIP: "10.0.0.1", Hostname: "db-1", Ports: "3306,6379"},
		{NodeIP: "10.0.0.2", Hostname: "db-2", Ports: "3306"},
	}
	if !reflect.DeepEqual(nodes, want) {
		t.Errorf("nodes = %+v, want %+v", nodes, want)
	}
}

func TestFileSourceFailsWhenNoTableHasNodeIPColumn(t *testing.T) {
	cfg := csvConfig()
	cfg.Columns = map[string]roster.Match{
		"node_ip": {Names: []string{"不存在的列"}},
	}
	src, err := New(cfg, roster.Defaults{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := src.Fetch(context.Background()); err == nil {
		t.Fatal("Fetch should fail when no table matches columns.node_ip")
	}
}

func TestNewRejectsUnknownFileFormat(t *testing.T) {
	cfg := csvConfig()
	cfg.Path = "testdata/nodes.bin"
	if _, err := New(cfg, roster.Defaults{}); err == nil {
		t.Fatal("New should fail for unsupported file extension without format hint")
	}
}
