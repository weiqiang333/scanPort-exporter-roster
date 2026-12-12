package source

import "strings"

// parseMarkdownTables extracts every pipe table from markdown content.
// A table is a header line, a separator line (--- / :---:), then data lines.
func parseMarkdownTables(content string) []table {
	var tables []table
	lines := strings.Split(content, "\n")
	for i := 0; i < len(lines); i++ {
		header, ok := markdownRow(lines[i])
		if !ok || i+1 >= len(lines) {
			continue
		}
		sep, ok := markdownRow(lines[i+1])
		if !ok || !isSeparatorRow(sep) {
			continue
		}
		tb := table{header: header}
		j := i + 2
		for ; j < len(lines); j++ {
			row, ok := markdownRow(lines[j])
			if !ok {
				break
			}
			tb.rows = append(tb.rows, row)
		}
		tables = append(tables, tb)
		i = j - 1
	}
	return tables
}

// markdownRow splits one "| a | b |" line into trimmed cells.
func markdownRow(line string) ([]string, bool) {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "|") {
		return nil, false
	}
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	// keep escaped pipes inside cells intact
	line = strings.ReplaceAll(line, `\|`, "\x00")
	parts := strings.Split(line, "|")
	cells := make([]string, len(parts))
	for i, p := range parts {
		cells[i] = strings.TrimSpace(strings.ReplaceAll(p, "\x00", "|"))
	}
	return cells, true
}

func isSeparatorRow(cells []string) bool {
	if len(cells) == 0 {
		return false
	}
	for _, c := range cells {
		c = strings.TrimSpace(c)
		if c == "" {
			return false
		}
		for _, r := range c {
			if r != '-' && r != ':' && r != ' ' {
				return false
			}
		}
		if !strings.Contains(c, "-") {
			return false
		}
	}
	return true
}
