package automation

import (
	"context"
	"errors"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
)

var calendarEventColumns = []CSVColumn{
	{Name: "title", Required: true},
	{Name: "starts_at", Required: true},
	{Name: "ends_at", Required: true},
	{Name: "description"},
	{Name: "location"},
	{Name: "type"},
	{Name: "all_day"},
	{Name: "visibility"},
}

var calendarEventHeader = []string{"title", "description", "location", "type", "starts_at", "ends_at", "all_day", "visibility"}

// ImportResult reports how many rows were accepted and which rows failed.
type ImportResult struct {
	Imported int        `json:"imported"`
	Errors   []CSVError `json:"errors"`
}

// ExportCalendarEvents writes the events the current user may see as CSV.
func ExportCalendarEvents(ctx context.Context, from, to time.Time) ([]byte, error) {
	events, err := academics.Events(ctx, from, to)
	if err != nil {
		return nil, err
	}

	rows := make([][]string, len(events))
	for i, event := range events {
		rows[i] = []string{
			event.Title,
			textValue(event.Description),
			textValue(event.Location),
			event.Type,
			event.StartsAt.Format(time.RFC3339),
			event.EndsAt.Format(time.RFC3339),
			strconv.FormatBool(event.AllDay),
			string(event.Visibility),
		}
	}

	return ExportCSV(calendarEventHeader, rows)
}

// ImportCalendarEvents validates every row, then writes all of them in one
// transaction unless dryRun is set. Any row error imports nothing.
func ImportCalendarEvents(ctx context.Context, data []byte, dryRun bool) (*ImportResult, error) {
	rows, problems, err := ParseCSV(data, calendarEventColumns)
	if err != nil {
		return nil, err
	}

	result := &ImportResult{Errors: problems}
	inputs := make([]academics.EventInput, 0, len(rows))
	for i, row := range rows {
		rowNumber := i + 2
		input, err := eventInputFromRow(row)
		if err != nil {
			result.Errors = append(result.Errors, csvErrorFor(rowNumber, err))

			continue
		}
		inputs = append(inputs, input)
	}

	if len(result.Errors) > 0 {
		return result, nil
	}
	if dryRun {
		result.Imported = len(inputs)

		return result, nil
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		for _, input := range inputs {
			if _, err := academics.CreateEvent(ctx, input); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	result.Imported = len(inputs)

	return result, nil
}

func eventInputFromRow(row map[string]string) (academics.EventInput, error) {
	input := academics.EventInput{
		Title:       row["title"],
		Description: row["description"],
		Location:    row["location"],
		Type:        row["type"],
	}

	starts, err := time.Parse(time.RFC3339, row["starts_at"])
	if err != nil {
		return input, web.Errorf(422, "Waktu mulai harus RFC3339.")
	}
	ends, err := time.Parse(time.RFC3339, row["ends_at"])
	if err != nil {
		return input, web.Errorf(422, "Waktu selesai harus RFC3339.")
	}
	input.StartsAt, input.EndsAt = starts, ends

	if value := row["all_day"]; value != "" {
		allDay, err := strconv.ParseBool(value)
		if err != nil {
			return input, web.Errorf(422, "Nilai all_day tidak valid.")
		}
		input.AllDay = allDay
	}

	if value := row["visibility"]; value != "" {
		visibility := academicsmodels.EventVisibility(value)
		if !visibility.Valid() {
			return input, web.Errorf(422, "Visibilitas tidak valid.")
		}
		input.Visibility = visibility
	}

	if err := academics.ValidateEvent(input); err != nil {
		return input, err
	}

	return input, nil
}

func csvErrorFor(row int, err error) CSVError {
	var webErr *web.Error
	if errors.As(err, &webErr) {
		return CSVError{Row: row, Message: webErr.Message}
	}

	return CSVError{Row: row, Message: err.Error()}
}

func textValue(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
