package merge

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"scanroster/internal/model"
)

const baseConfig = `# scanPort-exporter config
# static targets
scan_address_port:
  - node_ip: 192.168.1.10
    ports: "80"
    hostname: "manager"
  - node_ip: 192.168.1.99
    ports: "22"
    hostname: "manual"

timeout_ms: 200 # per-port dial timeout
process: 58
`

func decode(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := yaml.Unmarshal(data, &m); err != nil {
		t.Fatalf("result is not valid yaml: %v\n%s", err, data)
	}
	return m
}

func entries(t *testing.T, data []byte) []map[string]string {
	t.Helper()
	m := decode(t, data)
	raw, ok := m["scan_address_port"].([]any)
	if !ok {
		t.Fatalf("scan_address_port missing or not a list in:\n%s", data)
	}
	var out []map[string]string
	for _, e := range raw {
		em := e.(map[string]any)
		row := map[string]string{}
		for k, v := range em {
			row[k] = v.(string)
		}
		out = append(out, row)
	}
	return out
}

func TestMergeUpdatesExistingAndAppendsNew(t *testing.T) {
	nodes := []model.Node{
		{NodeIP: "192.168.1.10", Hostname: "manager", Ports: "80,443"},
		{NodeIP: "192.168.1.11", Hostname: "worker-1", Ports: "50001-50010"},
	}
	out, stats, err := Apply([]byte(baseConfig), nodes, Options{Strategy: "merge"})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if stats.Added != 1 || stats.Updated != 1 || stats.Removed != 0 {
		t.Errorf("stats = %+v, want added=1 updated=1 removed=0", stats)
	}
	got := entries(t, out)
	if len(got) != 3 {
		t.Fatalf("got %d entries, want 3:\n%s", len(got), out)
	}
	if got[0]["ports"] != "80,443" {
		t.Errorf("existing node ports = %q, want 80,443", got[0]["ports"])
	}
	if got[2]["node_ip"] != "192.168.1.11" || got[2]["hostname"] != "worker-1" {
		t.Errorf("appended entry = %v", got[2])
	}
	// untouched nodes, other keys and comments survive
	if got[1]["node_ip"] != "192.168.1.99" {
		t.Errorf("manual node lost: %v", got[1])
	}
	m := decode(t, out)
	if m["timeout_ms"] != 200 || m["process"] != 58 {
		t.Errorf("other keys changed: %v", m)
	}
	for _, comment := range []string{"# scanPort-exporter config", "# static targets", "# per-port dial timeout"} {
		if !strings.Contains(string(out), comment) {
			t.Errorf("comment %q lost:\n%s", comment, out)
		}
	}
}

func TestMergePruneRemovesNodesAbsentFromSources(t *testing.T) {
	nodes := []model.Node{{NodeIP: "192.168.1.10", Hostname: "manager", Ports: "80"}}
	out, stats, err := Apply([]byte(baseConfig), nodes, Options{Strategy: "merge", Prune: true})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if stats.Removed != 1 {
		t.Errorf("stats.Removed = %d, want 1", stats.Removed)
	}
	got := entries(t, out)
	if len(got) != 1 || got[0]["node_ip"] != "192.168.1.10" {
		t.Errorf("entries = %v, want only 192.168.1.10", got)
	}
}

func TestMergeCountsUnchangedNodes(t *testing.T) {
	nodes := []model.Node{{NodeIP: "192.168.1.10", Hostname: "manager", Ports: "80"}}
	_, stats, err := Apply([]byte(baseConfig), nodes, Options{Strategy: "merge"})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if stats.Unchanged != 1 || stats.Updated != 0 || stats.Added != 0 {
		t.Errorf("stats = %+v, want unchanged=1", stats)
	}
}

func TestReplaceRebuildsListFromSources(t *testing.T) {
	nodes := []model.Node{{NodeIP: "10.0.0.1", Hostname: "db-1", Ports: "3306"}}
	out, stats, err := Apply([]byte(baseConfig), nodes, Options{Strategy: "replace"})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	got := entries(t, out)
	if len(got) != 1 || got[0]["node_ip"] != "10.0.0.1" {
		t.Errorf("entries = %v, want only 10.0.0.1", got)
	}
	if stats.Added != 1 || stats.Removed != 2 {
		t.Errorf("stats = %+v, want added=1 removed=2", stats)
	}
	if !strings.Contains(string(out), "# per-port dial timeout") {
		t.Errorf("unrelated comment lost:\n%s", out)
	}
}

func TestApplyCreatesSectionWhenMissing(t *testing.T) {
	cfg := "timeout_ms: 200\n"
	nodes := []model.Node{{NodeIP: "10.0.0.1", Hostname: "db-1", Ports: "3306"}}
	out, stats, err := Apply([]byte(cfg), nodes, Options{Strategy: "merge"})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	got := entries(t, out)
	if len(got) != 1 || got[0]["node_ip"] != "10.0.0.1" {
		t.Errorf("entries = %v", got)
	}
	if stats.Added != 1 {
		t.Errorf("stats = %+v, want added=1", stats)
	}
}

func TestApplyDeduplicatesNodesLastWins(t *testing.T) {
	nodes := []model.Node{
		{NodeIP: "10.0.0.1", Hostname: "old", Ports: "22"},
		{NodeIP: "10.0.0.1", Hostname: "new", Ports: "80"},
	}
	out, _, err := Apply([]byte("timeout_ms: 200\n"), nodes, Options{Strategy: "merge"})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	got := entries(t, out)
	if len(got) != 1 || got[0]["hostname"] != "new" || got[0]["ports"] != "80" {
		t.Errorf("entries = %v, want single entry with last values", got)
	}
}

func TestApplyRejectsInvalidYAML(t *testing.T) {
	if _, _, err := Apply([]byte("scan_address_port: [oops"), nil, Options{Strategy: "merge"}); err == nil {
		t.Fatal("Apply should fail on invalid yaml")
	}
}
