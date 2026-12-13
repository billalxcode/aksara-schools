package automation_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	appmodels "app/models"
	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	"app/modules/automation"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	testkit "app/tests"
)

func TestExportCalendarEvents(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx, _ := calendarContext(t, client, school)
	start := time.Now().UTC().Truncate(time.Second)

	if _, err := academics.CreateEvent(ctx, academics.EventInput{Title: "Rapat Guru", StartsAt: start, EndsAt: start.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	data, err := automation.ExportCalendarEvents(ctx, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}

	records := readCSVRecords(t, data)
	if len(records) != 2 {
		t.Fatalf("records = %d, want a header and one event", len(records))
	}
	if records[0][0] != "title" || records[1][0] != "Rapat Guru" {
		t.Fatalf("records = %+v, want the title column and event", records)
	}
	if records[1][4] != start.Format(time.RFC3339) {
		t.Fatalf("starts_at = %q, want %q", records[1][4], start.Format(time.RFC3339))
	}
}

func TestExportEscapesFormulaTitle(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx, _ := calendarContext(t, client, school)
	start := time.Now().UTC().Truncate(time.Second)

	if _, err := academics.CreateEvent(ctx, academics.EventInput{Title: "=SUM(A1)", StartsAt: start, EndsAt: start.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	data, err := automation.ExportCalendarEvents(ctx, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}

	records := readCSVRecords(t, data)
	if records[1][0] != "'=SUM(A1)" {
		t.Fatalf("title = %q, want the formula neutralized", records[1][0])
	}
}

func TestImportDryRun(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx, _ := calendarContext(t, client, school)

	result, err := automation.ImportCalendarEvents(ctx, eventCSV(time.Now().UTC()), true)
	if err != nil {
		t.Fatal(err)
	}
	if result.Imported != 1 || len(result.Errors) != 0 {
		t.Fatalf("result = %+v, want one valid row", result)
	}

	count, err := model.Query[academicsmodels.CalendarEvent]().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("events = %d, want none after a dry run", count)
	}
}

func TestImportCalendarEvents(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx, user := calendarContext(t, client, school)

	result, err := automation.ImportCalendarEvents(ctx, eventCSV(time.Now().UTC()), false)
	if err != nil {
		t.Fatal(err)
	}
	if result.Imported != 1 || len(result.Errors) != 0 {
		t.Fatalf("result = %+v, want one imported row", result)
	}

	event, err := model.Query[academicsmodels.CalendarEvent]().WhereEq("title", "Rapat").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if event.CreatedBy == nil || *event.CreatedBy != user.ID {
		t.Fatalf("creator = %v, want %d", event.CreatedBy, user.ID)
	}
}

func TestImportReportsRowErrors(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx, _ := calendarContext(t, client, school)

	data := []byte("title,starts_at,ends_at,visibility\n" +
		"Rapat,bukan-waktu,2026-01-01T02:00:00Z,\n" +
		"Rapat,2026-01-01T01:00:00Z,2026-01-01T02:00:00Z,public\n" +
		"Rapat,2026-01-01T02:00:00Z,2026-01-01T01:00:00Z,\n")

	result, err := automation.ImportCalendarEvents(ctx, data, false)
	if err != nil {
		t.Fatal(err)
	}
	if result.Imported != 0 {
		t.Fatalf("imported = %d, want 0", result.Imported)
	}
	if len(result.Errors) != 3 {
		t.Fatalf("errors = %+v, want three", result.Errors)
	}
	for i, want := range []int{2, 3, 4} {
		if result.Errors[i].Row != want {
			t.Errorf("error %d row = %d, want %d", i, result.Errors[i].Row, want)
		}
	}

	count, err := model.Query[academicsmodels.CalendarEvent]().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("events = %d, want none", count)
	}
}

func TestImportAllOrNothing(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx, _ := calendarContext(t, client, school)

	start := time.Now().UTC().Truncate(time.Second)
	data := []byte(fmt.Sprintf(
		"title,starts_at,ends_at\nRapat,%s,%s\nRusak,bukan-waktu,%s\n",
		start.Format(time.RFC3339), start.Add(time.Hour).Format(time.RFC3339), start.Add(time.Hour).Format(time.RFC3339),
	))

	result, err := automation.ImportCalendarEvents(ctx, data, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Errors) != 1 || result.Imported != 0 {
		t.Fatalf("result = %+v, want one error and nothing imported", result)
	}

	count, err := model.Query[academicsmodels.CalendarEvent]().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("events = %d, want none", count)
	}
}

func TestImportRejectsUnknownColumn(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx, _ := calendarContext(t, client, school)

	data := []byte("title,starts_at,ends_at,secret\nRapat,2026-01-01T01:00:00Z,2026-01-01T02:00:00Z,x\n")
	if _, err := automation.ImportCalendarEvents(ctx, data, true); err == nil {
		t.Fatal("ImportCalendarEvents() accepted an unknown column")
	}
}

func eventCSV(start time.Time) []byte {
	return []byte(fmt.Sprintf(
		"title,starts_at,ends_at\nRapat,%s,%s\n",
		start.Format(time.RFC3339), start.Add(time.Hour).Format(time.RFC3339),
	))
}

func calendarContext(t *testing.T, client *laraveltest.Client, school platformmodels.School) (context.Context, appmodels.User) {
	t.Helper()

	membership := schoolMember(t, client, school)
	user := userOf(t, client, membership.UserID)

	return auth.WithUser(platform.WithSchool(client.Context(), &school), &user), user
}
