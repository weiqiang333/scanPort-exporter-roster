package source

import (
	"fmt"
	"strings"

	"scanroster/internal/model"
	"scanroster/internal/roster"
)

// table is a parsed document table: one header row plus data rows.
type table struct {
	header []string
	rows   [][]string
}

// nodesFromTables picks the first table whose header matches columns.node_ip
// and converts its rows into nodes.
func nodesFromTables(tables []table, cols map[string]roster.Match, defaults roster.Defaults) ([]model.Node, error) {
	for _, tb := range tables {
		idx := columnIndexes(tb.header, cols)
		if idx["node_ip"] < 0 {
			continue
		}
		return nodesFromTable(tb, idx, defaults), nil
	}
	return nil, fmt.Errorf("no table found with a header matching columns.node_ip %v", cols["node_ip"].Names)
}

// columnIndexes maps node fields to header positions, -1 when unmatched.
func columnIndexes(header []string, cols map[string]roster.Match) map[string]int {
	idx := map[string]int{"node_ip": -1, "hostname": -1, "ports": -1}
	for field, match := range cols {
		if _, ok := idx[field]; !ok {
			continue
		}
		for i, h := range header {
			if match.Matches(h) {
				idx[field] = i
				break
			}
		}
	}
	return idx
}

func nodesFromTable(tb table, idx map[string]int, defaults roster.Defaults) []model.Node {
	var nodes []model.Node
	for _, row := range tb.rows {
		ip := strings.TrimSpace(cell(row, idx["node_ip"]))
		if ip == "" {
			continue
		}
		hostname := strings.TrimSpace(cell(row, idx["hostname"]))
		if hostname == "" {
			hostname = ip
		}
		ports := strings.TrimSpace(cell(row, idx["ports"]))
		if ports == "" {
			ports = defaults.Ports
		}
		nodes = append(nodes, model.Node{NodeIP: ip, Hostname: hostname, Ports: ports})
	}
	return nodes
}

func cell(row []string, i int) string {
	if i < 0 || i >= len(row) {
		return ""
	}
	return row[i]
}
