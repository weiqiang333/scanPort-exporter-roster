package roster

// RowFilter selects table rows by keyword: only rows whose Column cell
// contains at least one ContainsAny keyword are kept (OR semantics).
// An empty Column or keyword list disables filtering.
type RowFilter struct {
	Column      string   `yaml:"column"`       // regex matched against the header, e.g. "账号.*"
	ContainsAny []string `yaml:"contains_any"` // keywords, e.g. ["阿里云", "ECS /", "AWS "]
}

// HostnameRule cleans up long hostname values by splitting on whitespace.
type HostnameRule struct {
	Take string `yaml:"take"` // last_word | first_word; empty keeps the value as-is
}
