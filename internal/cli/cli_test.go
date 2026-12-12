package cli

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

const initialConfig = `# scanPort-exporter config
scan_address_port:
  - node_ip: 192.168.1.10
    ports: "80"
    hostname: "manager"

timeout_ms: 200 # keep me
`

const nodesCSV = "IP地址,主机名,端口\n192.168.1.10,manager,\"80,443\"\n192.168.1.11,worker-1,50001-50010\n"

// setup writes a roster config, a csv source and a target config into a temp
// dir and returns the roster path plus the target config path.
func setup(t *testing.T, extraRoster string) (rosterPath, configPath string) {
	t.Helper()
	dir := t.TempDir()
	configPath = filepath.Join(dir, "config.yml")
	csvPath := filepath.Join(dir, "nodes.csv")
	rosterPath = filepath.Join(dir, "scanroster.yml")
	if err := os.WriteFile(configPath, []byte(initialConfig), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(csvPath, []byte(nodesCSV), 0o644); err != nil {
		t.Fatal(err)
	}
	roster := fmt.Sprintf(`target:
  config_file: %q
strategy: merge
defaults:
  ports: "9100"
sources:
  - name: csv
    type: file
    path: %q
    columns:
      node_ip: ["IP地址", "ip"]
      hostname: "主机名"
      ports: "端口"
`, configPath, csvPath)
	roster += extraRoster
	if err := os.WriteFile(rosterPath, []byte(roster), 0o644); err != nil {
		t.Fatal(err)
	}
	return rosterPath, configPath
}

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut strings.Builder
	code := Run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestSyncUpdatesTargetConfigEndToEnd(t *testing.T) {
	rosterPath, configPath := setup(t, "")
	code, out, errOut := run(t, "sync", "-roster", rosterPath)
	if code != 0 {
		t.Fatalf("exit = %d, stderr: %s", code, errOut)
	}
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)
	for _, want := range []string{"192.168.1.11", "worker-1", "50001-50010", "80,443", "# keep me"} {
		if !strings.Contains(got, want) {
			t.Errorf("config missing %q:\n%s", want, got)
		}
	}
	if !strings.Contains(out, "added=1") || !strings.Contains(out, "updated=1") {
		t.Errorf("stdout missing stats: %s", out)
	}
}

func TestSyncDryRunLeavesFileUntouched(t *testing.T) {
	rosterPath, configPath := setup(t, "")
	code, out, errOut := run(t, "sync", "-roster", rosterPath, "-dry-run")
	if code != 0 {
		t.Fatalf("exit = %d, stderr: %s", code, errOut)
	}
	data, _ := os.ReadFile(configPath)
	if string(data) != initialConfig {
		t.Errorf("dry-run modified the file:\n%s", data)
	}
	if !strings.Contains(out, "192.168.1.11") {
		t.Errorf("dry-run output should preview the new config: %s", out)
	}
}

func TestSyncStrategyFlagOverridesRoster(t *testing.T) {
	rosterPath, configPath := setup(t, "")
	code, _, errOut := run(t, "sync", "-roster", rosterPath, "-strategy", "replace", "-prune")
	if code != 0 {
		t.Fatalf("exit = %d, stderr: %s", code, errOut)
	}
	data, _ := os.ReadFile(configPath)
	got := string(data)
	if !strings.Contains(got, "192.168.1.11") {
		t.Errorf("replace result missing fetched node:\n%s", got)
	}
	if strings.Contains(got, "timeout_ms") == false {
		t.Errorf("replace must keep unrelated keys:\n%s", got)
	}
}

func TestSyncCallsReloadOnlyWhenChanged(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/reload" {
			hits.Add(1)
		}
		w.Write([]byte("ok"))
	}))
	defer srv.Close()

	rosterPath, _ := setup(t, "")
	code, _, errOut := run(t, "sync", "-roster", rosterPath, "-reload-url", srv.URL+"/reload")
	if code != 0 {
		t.Fatalf("exit = %d, stderr: %s", code, errOut)
	}
	if hits.Load() != 1 {
		t.Fatalf("reload hits = %d, want 1", hits.Load())
	}
	// second run: nothing changed, no reload
	code, _, errOut = run(t, "sync", "-roster", rosterPath, "-reload-url", srv.URL+"/reload")
	if code != 0 {
		t.Fatalf("second exit = %d, stderr: %s", code, errOut)
	}
	if hits.Load() != 1 {
		t.Errorf("reload hits after no-op = %d, want still 1", hits.Load())
	}
}

func TestSyncToleratesOptionalSourceFailure(t *testing.T) {
	dir := t.TempDir()
	rosterPath, _ := setup(t, fmt.Sprintf(`  - name: broken
    type: file
    path: %q
    optional: true
    columns:
      node_ip: "ip"
`, filepath.Join(dir, "missing.csv")))
	code, _, errOut := run(t, "sync", "-roster", rosterPath)
	if code != 0 {
		t.Fatalf("exit = %d, stderr: %s", code, errOut)
	}
	if !strings.Contains(errOut, "broken") {
		t.Errorf("stderr should warn about optional source: %s", errOut)
	}
}

func TestSyncFailsOnRequiredSourceFailure(t *testing.T) {
	rosterPath, configPath := setup(t, "")
	// point the source at a missing file by rewriting the roster
	data, _ := os.ReadFile(rosterPath)
	broken := strings.Replace(string(data), "nodes.csv", "missing.csv", 1)
	os.WriteFile(rosterPath, []byte(broken), 0o644)

	code, _, errOut := run(t, "sync", "-roster", rosterPath)
	if code == 0 {
		t.Fatal("exit should be non-zero when a required source fails")
	}
	if !strings.Contains(errOut, "csv") {
		t.Errorf("stderr should name the failing source: %s", errOut)
	}
	after, _ := os.ReadFile(configPath)
	if string(after) != initialConfig {
		t.Errorf("target config must stay untouched on failure:\n%s", after)
	}
}

func TestSyncFailsOnMissingRosterFile(t *testing.T) {
	code, _, errOut := run(t, "sync", "-roster", filepath.Join(t.TempDir(), "nope.yml"))
	if code == 0 {
		t.Fatal("exit should be non-zero for missing roster file")
	}
	if errOut == "" {
		t.Error("stderr should explain the failure")
	}
}

func TestVersionCommand(t *testing.T) {
	code, out, _ := run(t, "version")
	if code != 0 || !strings.Contains(out, "scanroster") {
		t.Errorf("version: exit=%d out=%q", code, out)
	}
}

func TestUnknownCommandFails(t *testing.T) {
	code, _, errOut := run(t, "bogus")
	if code == 0 || errOut == "" {
		t.Errorf("unknown command: exit=%d stderr=%q", code, errOut)
	}
}
