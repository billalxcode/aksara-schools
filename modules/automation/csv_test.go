package automation_test

import (
	"bytes"
	"encoding/csv"
	"testing"

	"app/modules/automation"
)

func TestParseCSV(t *testing.T) {
	data := []byte("name,email,note\n Budi ,budi@example.com, halo \nSiti,siti@example.com,\n")

	rows, problems, err := automation.ParseCSV(data, []automation.CSVColumn{
		{Name: "name", Required: true},
		{Name: "email", Required: true},
		{Name: "note"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Fatalf("problems = %+v, want none", problems)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}
	if rows[0]["name"] != "Budi" || rows[0]["note"] != "halo" {
		t.Fatalf("row = %+v, want trimmed values", rows[0])
	}
}

func TestParseCSVReportsRequired(t *testing.T) {
	data := []byte("name,email\nBudi,\n,budi@example.com\n")

	rows, problems, err := automation.ParseCSV(data, []automation.CSVColumn{
		{Name: "name", Required: true},
		{Name: "email", Required: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want every data row returned", len(rows))
	}
	if len(problems) != 2 {
		t.Fatalf("problems = %+v, want two", problems)
	}
	if problems[0].Row != 2 || problems[0].Field != "email" || problems[0].Message == "" {
		t.Fatalf("first problem = %+v, want row 2 email", problems[0])
	}
	if problems[1].Row != 3 || problems[1].Field != "name" {
		t.Fatalf("second problem = %+v, want row 3 name", problems[1])
	}
}

func TestParseCSVRejectsUnknownColumn(t *testing.T) {
	if _, _, err := automation.ParseCSV([]byte("name,secret\nBudi,x\n"), []automation.CSVColumn{{Name: "name"}}); err == nil {
		t.Fatal("ParseCSV() accepted an unknown column")
	}
}

func TestParseCSVRejectsDuplicateHeader(t *testing.T) {
	if _, _, err := automation.ParseCSV([]byte("name,name\nBudi,Siti\n"), []automation.CSVColumn{{Name: "name"}}); err == nil {
		t.Fatal("ParseCSV() accepted a duplicate column")
	}
}

func TestParseCSVRejectsEmpty(t *testing.T) {
	if _, _, err := automation.ParseCSV(nil, []automation.CSVColumn{{Name: "name"}}); err == nil {
		t.Fatal("ParseCSV() accepted an empty file")
	}
}

func TestExportCSV(t *testing.T) {
	data, err := automation.ExportCSV([]string{"name", "email"}, [][]string{{"Budi", "budi@example.com"}})
	if err != nil {
		t.Fatal(err)
	}

	records := readCSVRecords(t, data)
	if len(records) != 2 || records[0][0] != "name" || records[1][1] != "budi@example.com" {
		t.Fatalf("records = %+v, want the header and one row", records)
	}
}

func TestExportCSVNeutralizesFormulas(t *testing.T) {
	risky := []string{"=SUM(A1)", "+x", "-5", "@cmd", "\tx", "normal"}

	data, err := automation.ExportCSV([]string{"a", "b", "c", "d", "e", "f"}, [][]string{risky})
	if err != nil {
		t.Fatal(err)
	}

	records := readCSVRecords(t, data)
	want := []string{"'=SUM(A1)", "'+x", "'-5", "'@cmd", "'\tx", "normal"}
	for i, value := range want {
		if records[1][i] != value {
			t.Errorf("field %d = %q, want %q", i, records[1][i], value)
		}
	}
}

func readCSVRecords(t *testing.T, data []byte) [][]string {
	t.Helper()

	records, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}

	return records
}
