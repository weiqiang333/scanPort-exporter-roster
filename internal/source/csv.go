package source

import (
	"bytes"
	"encoding/csv"
	"fmt"
)

// parseCSVTables reads CSV content whose first record is the header row.
func parseCSVTables(data []byte) ([]table, error) {
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("parse csv: %w", err)
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("csv is empty")
	}
	return []table{{header: records[0], rows: records[1:]}}, nil
}
