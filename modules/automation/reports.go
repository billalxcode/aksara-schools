package automation

import (
	"context"
	"net/http"
	"regexp"
	"time"

	"go.laravel.com/web"

	"app/modules/academics"
)

// ReportColumn is one column of a report.
type ReportColumn struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// ReportFilters narrows a report. Zero times use the source report's default.
type ReportFilters struct {
	From time.Time
	To   time.Time
}

// ReportSummary describes a report without running it.
type ReportSummary struct {
	Key         string         `json:"key"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Columns     []ReportColumn `json:"columns"`
}

// ReportResult is a report's formatted rows, aligned with its columns.
type ReportResult struct {
	Key     string
	Columns []ReportColumn
	Rows    [][]string
}

type reportDefinition struct {
	summary ReportSummary
	run     func(ctx context.Context, filters ReportFilters) ([][]string, error)
}

var reportKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`)

// reportDefinitions is the report registry. Reports only read data their
// source already scopes to the tenant and the current user.
var reportDefinitions = []reportDefinition{
	{
		summary: ReportSummary{
			Key:         "calendar.events",
			Name:        "Event Kalender",
			Description: "Event kalender sekolah pada rentang tanggal.",
			Columns: []ReportColumn{
				{Key: "title", Label: "Judul"},
				{Key: "type", Label: "Tipe"},
				{Key: "starts_at", Label: "Mulai"},
				{Key: "ends_at", Label: "Selesai"},
				{Key: "visibility", Label: "Visibilitas"},
			},
		},
		run: func(ctx context.Context, filters ReportFilters) ([][]string, error) {
			events, err := academics.Events(ctx, filters.From, filters.To)
			if err != nil {
				return nil, err
			}

			rows := make([][]string, len(events))
			for i, event := range events {
				rows[i] = []string{
					event.Title,
					event.Type,
					event.StartsAt.Format(time.RFC3339),
					event.EndsAt.Format(time.RFC3339),
					string(event.Visibility),
				}
			}

			return rows, nil
		},
	},
}

// Reports lists the available reports.
func Reports() []ReportSummary {
	summaries := make([]ReportSummary, len(reportDefinitions))
	for i, definition := range reportDefinitions {
		summary := definition.summary
		summary.Columns = append([]ReportColumn(nil), summary.Columns...)
		summaries[i] = summary
	}

	return summaries
}

// RunReport runs one report in the tenant of ctx.
func RunReport(ctx context.Context, key string, filters ReportFilters) (*ReportResult, error) {
	definition, ok := findReport(key)
	if !ok {
		return nil, web.Errorf(http.StatusNotFound, "Report tidak ditemukan.")
	}

	rows, err := definition.run(ctx, filters)
	if err != nil {
		return nil, err
	}

	return &ReportResult{
		Key:     definition.summary.Key,
		Columns: definition.summary.Columns,
		Rows:    rows,
	}, nil
}

// ExportReport runs a report and writes it as a safe CSV.
func ExportReport(ctx context.Context, key string, filters ReportFilters) ([]byte, error) {
	result, err := RunReport(ctx, key, filters)
	if err != nil {
		return nil, err
	}

	header := make([]string, len(result.Columns))
	for i, column := range result.Columns {
		header[i] = column.Label
	}

	return ExportCSV(header, result.Rows)
}

func findReport(key string) (reportDefinition, bool) {
	if !reportKeyPattern.MatchString(key) {
		return reportDefinition{}, false
	}

	for _, definition := range reportDefinitions {
		if definition.summary.Key == key {
			return definition, true
		}
	}

	return reportDefinition{}, false
}
