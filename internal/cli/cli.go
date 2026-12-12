// Package cli wires sources, merge and the target config file into the
// scanroster command line.
package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"scanroster/internal/merge"
	"scanroster/internal/model"
	"scanroster/internal/roster"
	"scanroster/internal/source"
)

// Version is overridden at build time via -ldflags "-X scanroster/internal/cli.Version=...".
var Version = "dev"

// Run executes one command and returns the process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return 2
	}
	switch args[0] {
	case "sync":
		return runSync(args[1:], stdout, stderr)
	case "version":
		fmt.Fprintf(stdout, "scanroster %s\n", Version)
		return 0
	case "help", "-h", "--help":
		usage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n", args[0])
		usage(stderr)
		return 2
	}
}

func usage(w io.Writer) {
	fmt.Fprint(w, `scanroster - keep scanPort-exporter node lists in sync

Usage:
  scanroster sync [flags]     fetch nodes from sources and update the config
  scanroster version          print version
  scanroster help             show this help

Sync flags:
  -roster string       roster config path (default "scanroster.yml")
  -config string       override target config file path
  -strategy string     override strategy: merge | replace
  -prune               remove nodes absent from sources (merge strategy)
  -dry-run             print the resulting config without writing
  -reload-url string   GET this URL after a changed write (exporter /reload)
`)
}

func runSync(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("sync", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rosterPath := fs.String("roster", "scanroster.yml", "roster config path")
	configOverride := fs.String("config", "", "override target config file path")
	strategy := fs.String("strategy", "", "override strategy: merge | replace")
	prune := fs.Bool("prune", false, "remove nodes absent from sources")
	dryRun := fs.Bool("dry-run", false, "print result without writing")
	reloadURL := fs.String("reload-url", "", "reload URL called after a changed write")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	cfg, err := roster.Load(*rosterPath)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	if *configOverride != "" {
		cfg.Target.ConfigFile = *configOverride
	}
	if *strategy != "" {
		cfg.Strategy = *strategy
	}
	if *reloadURL != "" {
		cfg.Target.ReloadURL = *reloadURL
	}
	cfg.Prune = cfg.Prune || *prune

	nodes, ok := fetchAll(cfg, stdout, stderr)
	if !ok {
		return 1
	}

	data, err := os.ReadFile(cfg.Target.ConfigFile)
	if err != nil && !os.IsNotExist(err) {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	out, stats, err := merge.Apply(data, nodes, merge.Options{Strategy: cfg.Strategy, Prune: cfg.Prune})
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}

	if *dryRun {
		fmt.Fprintf(stdout, "dry-run: added=%d updated=%d removed=%d unchanged=%d\n",
			stats.Added, stats.Updated, stats.Removed, stats.Unchanged)
		stdout.Write(out)
		return 0
	}
	if err := atomicWrite(cfg.Target.ConfigFile, out); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	fmt.Fprintf(stdout, "synced %s: added=%d updated=%d removed=%d unchanged=%d\n",
		cfg.Target.ConfigFile, stats.Added, stats.Updated, stats.Removed, stats.Unchanged)

	if cfg.Target.ReloadURL != "" && stats.Changed() {
		if err := reload(cfg.Target.ReloadURL); err != nil {
			fmt.Fprintln(stderr, "error: config written but reload failed:", err)
			return 1
		}
		fmt.Fprintf(stdout, "reloaded %s\n", cfg.Target.ReloadURL)
	}
	return 0
}

// fetchAll collects nodes from every source; optional sources may fail.
func fetchAll(cfg *roster.Config, stdout, stderr io.Writer) ([]model.Node, bool) {
	ctx := context.Background()
	var nodes []model.Node
	for _, sc := range cfg.Sources {
		src, err := source.New(sc, cfg.Defaults)
		if err == nil {
			var ns []model.Node
			ns, err = src.Fetch(ctx)
			if err == nil {
				fmt.Fprintf(stdout, "source %q: %d nodes\n", sc.Name, len(ns))
				nodes = append(nodes, ns...)
				continue
			}
		}
		if sc.Optional {
			fmt.Fprintf(stderr, "warning: optional source %q skipped: %v\n", sc.Name, err)
			continue
		}
		fmt.Fprintf(stderr, "error: source %q: %v\n", sc.Name, err)
		return nil, false
	}
	return nodes, true
}

// atomicWrite replaces the target file via temp-file + rename so a crash
// never leaves a half-written config behind.
func atomicWrite(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".scanroster-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func reload(url string) error {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: unexpected status %s", url, resp.Status)
	}
	return nil
}
