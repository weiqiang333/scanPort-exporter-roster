package source

import (
	"fmt"
	"strings"

	"golang.org/x/net/html"
)

// parseHTMLTables extracts every top-level <table> from an HTML document.
// The first <tr> of each table is treated as the header row.
func parseHTMLTables(content string) ([]table, error) {
	doc, err := html.Parse(strings.NewReader(content))
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}
	var tables []table
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if isElement(n, "table") {
			tables = append(tables, extractHTMLTable(n))
			return // nested tables belong to the outer cell text, skip them
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return tables, nil
}

func extractHTMLTable(t *html.Node) table {
	var tb table
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if isElement(n, "table") && n != t {
			return
		}
		if isElement(n, "tr") {
			row := htmlRowCells(n)
			if tb.header == nil {
				tb.header = row
			} else {
				tb.rows = append(tb.rows, row)
			}
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(t)
	return tb
}

func htmlRowCells(tr *html.Node) []string {
	var cells []string
	for c := tr.FirstChild; c != nil; c = c.NextSibling {
		if isElement(c, "td") || isElement(c, "th") {
			cells = append(cells, textContent(c))
		}
	}
	return cells
}

func textContent(n *html.Node) string {
	var sb strings.Builder
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			sb.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.Join(strings.Fields(sb.String()), " ")
}

func isElement(n *html.Node, tag string) bool {
	return n.Type == html.ElementNode && n.Data == tag
}
