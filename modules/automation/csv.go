package automation

import (
	"bytes"
	"encoding/csv"
	"net/http"
	"strings"

	"go.laravel.com/web"
)

// CSVColumn declares one import column.
type CSVColumn struct {
	Name     string
	Required bool
}

// CSVError is one row-level problem in an import.
type CSVError struct {
	Row     int    `json:"row"`
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

// ParseCSV reads a CSV with a validated header. Every data row is returned,
// valid or not, together with row-level problems; the caller decides whether
// to reject the file. Header problems are returned as an error.
func ParseCSV(data []byte, columns []CSVColumn) ([]map[string]string, []CSVError, error) {
	reader := csv.NewReader(bytes.NewReader(data))
	reader.FieldsPerRecord = -1

	records, err := reader.ReadAll()
	if err != nil {
		return nil, nil, web.Errorf(http.StatusUnprocessableEntity, "File CSV tidak valid: %s.", err)
	}
	if len(records) == 0 {
		return nil, nil, web.Errorf(http.StatusUnprocessableEntity, "File CSV kosong.")
	}

	known := make(map[string]CSVColumn, len(columns))
	for _, column := range columns {
		known[column.Name] = column
	}

	index := make(map[string]int, len(records[0]))
	for i, raw := range records[0] {
		name := strings.TrimSpace(strings.TrimPrefix(raw, "\ufeff"))
		if name == "" {
			return nil, nil, web.Errorf(http.StatusUnprocessableEntity, "Header CSV berisi kolom kosong.")
		}
		if _, ok := known[name]; !ok {
			return nil, nil, web.Errorf(http.StatusUnprocessableEntity, "Kolom tidak dikenal: %s.", name)
		}
		if _, duplicate := index[name]; duplicate {
			return nil, nil, web.Errorf(http.StatusUnprocessableEntity, "Kolom duplikat: %s.", name)
		}
		index[name] = i
	}

	for _, column := range columns {
		if _, ok := index[column.Name]; column.Required && !ok {
			return nil, nil, web.Errorf(http.StatusUnprocessableEntity, "Kolom wajib tidak ditemukan: %s.", column.Name)
		}
	}

	rows := make([]map[string]string, 0, len(records)-1)
	var problems []CSVError
	for n, record := range records[1:] {
		rowNumber := n + 2
		values := make(map[string]string, len(index))
		for name, i := range index {
			if i < len(record) {
				values[name] = strings.TrimSpace(record[i])
			}
		}
		for _, column := range columns {
			if column.Required && values[column.Name] == "" {
				problems = append(problems, CSVError{Row: rowNumber, Field: column.Name, Message: "Wajib diisi."})
			}
		}
		rows = append(rows, values)
	}

	return rows, problems, nil
}

// ExportCSV writes a header and rows, neutralizing spreadsheet formulas.
func ExportCSV(columns []string, rows [][]string) ([]byte, error) {
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)

	if err := writer.Write(columns); err != nil {
		return nil, err
	}
	for _, row := range rows {
		record := make([]string, len(row))
		for i, value := range row {
			record[i] = NeutralizeCSVFormula(value)
		}
		if err := writer.Write(record); err != nil {
			return nil, err
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}

// NeutralizeCSVFormula prefixes values a spreadsheet would run as a formula.
func NeutralizeCSVFormula(value string) string {
	if value == "" {
		return value
	}

	switch value[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + value
	}

	return value
}
