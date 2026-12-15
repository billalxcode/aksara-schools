package school

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/modules/automation"
	"app/modules/platform"
)

type reportIndexQuery struct {
	Report string `json:"report"`
	From   string `json:"from"`
	To     string `json:"to"`
}

// ReportsPage renders the available reports and one result.
func ReportsPage(r *web.Request) *web.Response {
	if _, ok := platform.SchoolFrom(r); !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	var params reportIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	summaries := automation.Reports()
	known := false
	for _, summary := range summaries {
		if summary.Key == params.Report {
			known = true
		}
	}
	selected := params.Report
	if !known {
		selected = ""
	}

	from, to := reportRange(params.From, params.To)

	var result inertia.Props
	if selected != "" {
		run, err := automation.RunReport(r, selected, automation.ReportFilters{From: from, To: to})
		if err != nil {
			return web.Fail(err)
		}

		result = inertia.Props{"key": run.Key, "columns": run.Columns, "rows": run.Rows}
	}

	return inertia.Render("School/Admin/Reports/Index", inertia.Props{
		"reports": summaries,
		"filters": inertia.Props{"report": selected, "from": params.From, "to": params.To},
		"result":  result,
	})
}

// ExportReport downloads one report as CSV.
func ExportReport(r *web.Request) *web.Response {
	if _, ok := platform.SchoolFrom(r); !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	key := strings.TrimSpace(r.URL.Query().Get("report"))
	if key == "" {
		return web.Abort(http.StatusNotFound)
	}

	from, to := reportRange(r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	data, err := automation.ExportReport(r, key, automation.ReportFilters{From: from, To: to})
	if err != nil {
		return web.Fail(err)
	}

	header := http.Header{}
	header.Set("Content-Type", "text/csv; charset=utf-8")
	header.Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", "laporan-"+key+".csv"))

	return &web.Response{Header: header, Body: data}
}

func reportRange(from, to string) (time.Time, time.Time) {
	parse := func(value string) time.Time {
		value = strings.TrimSpace(value)
		if value == "" {
			return time.Time{}
		}

		parsed, err := date.Parse(value)
		if err != nil {
			return time.Time{}
		}

		return parsed.In(time.UTC)
	}

	return parse(from), parse(to)
}
