// Package model defines the normalized node vocabulary shared by all sources
// and the merge layer.
package model

// Node is one scan target extracted from a source, normalized to the
// scanPort-exporter config vocabulary: node_ip, hostname, ports.
type Node struct {
	NodeIP   string
	Hostname string
	Ports    string
}
