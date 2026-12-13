package automation_test

import (
	"testing"
	"time"

	"app/modules/academics"
	"app/modules/automation"
	platformfactories "app/modules/platform/database/factories"
	testkit "app/tests"
)

func TestReportsListsDefinitions(t *testing.T) {
	summaries := automation.Reports()
	if len(summaries) == 0 {
		t.Fatal("no reports are registered")
	}

	found := false
	for _, summary := range summaries {
		if summary.Key != "calendar.events" {
			continue
		}
		found = true

		if summary.Name == "" || summary.Description == "" {
			t.Fatalf("summary = %+v, want a name and description", summary)
		}
		if len(summary.Columns) != 5 || summary.Columns[0].Label != "Judul" {
			t.Fatalf("columns = %+v, want the calendar columns", summary.Columns)
		}
	}
	if !found {
		t.Fatal("calendar.events is not registered")
	}
}

func TestRunReport(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx, _ := calendarContext(t, client, school)
	start := time.Now().UTC().Truncate(time.Second)

	if _, err := academics.CreateEvent(ctx, academics.EventInput{Title: "Rapat", StartsAt: start, EndsAt: start.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	result, err := automation.RunReport(ctx, "calendar.events", automation.ReportFilters{})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(result.Rows))
	}
	if len(result.Rows[0]) != len(result.Columns) {
		t.Fatalf("row = %+v, want one value per column", result.Rows[0])
	}
	if result.Rows[0][0] != "Rapat" {
		t.Fatalf("title = %q, want Rapat", result.Rows[0][0])
	}
}

func TestRunReportIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA, _ := calendarContext(t, client, schoolA)
	ctxB, _ := calendarContext(t, client, schoolB)
	start := time.Now().UTC().Truncate(time.Second)

	if _, err := academics.CreateEvent(ctxA, academics.EventInput{Title: "Hanya A", StartsAt: start, EndsAt: start.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	result, err := automation.RunReport(ctxB, "calendar.events", automation.ReportFilters{})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Rows) != 0 {
		t.Fatalf("rows = %+v, want none for school B", result.Rows)
	}
}

func TestRunReportHidesPrivateEvent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctxA, _ := calendarContext(t, client, school)
	ctxB, _ := calendarContext(t, client, school)
	start := time.Now().UTC().Truncate(time.Second)

	if _, err := academics.CreateEvent(ctxA, academics.EventInput{
		Title:      "Catatan pribadi",
		StartsAt:   start,
		EndsAt:     start.Add(time.Hour),
		Visibility: "private",
	}); err != nil {
		t.Fatal(err)
	}

	result, err := automation.RunReport(ctxB, "calendar.events", automation.ReportFilters{})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Rows) != 0 {
		t.Fatalf("rows = %+v, want the private event hidden", result.Rows)
	}
}

func TestRunReportRejectsUnknownKey(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx, _ := calendarContext(t, client, school)

	if _, err := automation.RunReport(ctx, "missing.report", automation.ReportFilters{}); !isErrorStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestExportReport(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx, _ := calendarContext(t, client, school)
	start := time.Now().UTC().Truncate(time.Second)

	if _, err := academics.CreateEvent(ctx, academics.EventInput{Title: "=SUM(A1)", StartsAt: start, EndsAt: start.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	data, err := automation.ExportReport(ctx, "calendar.events", automation.ReportFilters{})
	if err != nil {
		t.Fatal(err)
	}

	records := readCSVRecords(t, data)
	if records[0][0] != "Judul" {
		t.Fatalf("header = %+v, want the column labels", records[0])
	}
	if records[1][0] != "'=SUM(A1)" {
		t.Fatalf("title = %q, want the formula neutralized", records[1][0])
	}
}
