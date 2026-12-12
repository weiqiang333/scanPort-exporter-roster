package source

import (
	"fmt"
	"regexp"
	"strings"

	"scanroster/internal/model"
	"scanroster/internal/roster"
)

// nodesFromTablesWithRules wraps nodesFromTables with the optional row filter
// and hostname cleanup configured on a source. It keeps the original extraction
// path untouched: filter rows first, extract nodes, then reshape hostnames.
func nodesFromTablesWithRules(tables []table, cfg roster.SourceConfig, defaults roster.Defaults) ([]model.Node, error) {
	filtered, err := applyRowFilter(tables, cfg.RowFilter)
	if err != nil {
		return nil, fmt.Errorf("source %q: %w", cfg.Name, err)
	}
	nodes, err := nodesFromTables(filtered, cfg.Columns, defaults)
	if err != nil {
		return nil, err
	}
	applyHostnameRule(nodes, cfg.Hostname)
	return nodes, nil
}

// applyRowFilter keeps only rows whose filter-column cell contains any keyword
// (OR semantics). The filter column is located by a regex over the header, so it
// can differ from the node_ip column. Tables without a matching header, or an
// unconfigured filter, pass through unchanged.
func applyRowFilter(tables []table, f roster.RowFilter) ([]table, error) {
	if f.Column == "" || len(f.ContainsAny) == 0 {
		return tables, nil
	}
	re, err := regexp.Compile(f.Column)
	if err != nil {
		return nil, fmt.Errorf("row_filter.column invalid regex %q: %w", f.Column, err)
	}
	out := make([]table, 0, len(tables))
	for _, tb := range tables {
		idx := -1
		for i, h := range tb.header {
			if re.MatchString(strings.TrimSpace(h)) {
				idx = i
				break
			}
		}
		if idx < 0 {
			out = append(out, tb)
			continue
		}
		kept := table{header: tb.header}
		for _, row := range tb.rows {
			if containsAny(cell(row, idx), f.ContainsAny) {
				kept.rows = append(kept.rows, row)
			}
		}
		out = append(out, kept)
	}
	return out, nil
}

// containsAny reports whether v contains at least one keyword, case-insensitively.
func containsAny(v string, keywords []string) bool {
	lv := strings.ToLower(v)
	for _, kw := range keywords {
		if kw != "" && strings.Contains(lv, strings.ToLower(kw)) {
			return true
		}
	}
	return false
}

// applyHostnameRule reshapes each hostname in place according to the rule.
func applyHostnameRule(nodes []model.Node, r roster.HostnameRule) {
	if r.Take == "" {
		return
	}
	for i := range nodes {
		nodes[i].Hostname = takeWord(nodes[i].Hostname, r.Take)
	}
}

// takeWord splits s on whitespace and returns the requested field.
func takeWord(s, mode string) string {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return s
	}
	switch mode {
	case "last_word":
		return fields[len(fields)-1]
	case "first_word":
		return fields[0]
	default:
		return s
	}
}
