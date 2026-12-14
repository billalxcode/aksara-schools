package school

import (
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/modules/finance/models"
	"app/modules/platform"
)

type paymentIndexQuery struct {
	Method string `json:"method"`
	Search string `json:"search"`
	Page   int    `json:"page"`
}

// Payments renders the payment ledger across invoices.
func Payments(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	var params paymentIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	perPage := 10
	page := params.Page
	if page < 1 {
		page = 1
	}

	query := model.Query[models.StudentPayment]().WhereEq("school_id", school.ID)
	if params.Method != "" {
		query = query.WhereEq("method", params.Method)
	}
	if params.Search != "" {
		query = query.WhereRaw("reference ILIKE ?", "%"+params.Search+"%")
	}

	total, err := query.Count(r)
	if err != nil {
		return web.Fail(err)
	}

	rows, err := query.With("invoice", "receipt").OrderByDesc("id").Limit(perPage).Offset((page - 1) * perPage).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	lastPage := (total + perPage - 1) / perPage
	if lastPage < 1 {
		lastPage = 1
	}

	payments := make([]inertia.Props, 0, len(rows))
	for _, payment := range rows {
		item := inertia.Props{
			"id":        payment.ID,
			"amount":    payment.Amount.String(),
			"method":    payment.Method,
			"paidOn":    payment.PaidOn.String(),
			"invoiceId": payment.InvoiceID,
		}
		if payment.Reference != nil {
			item["reference"] = *payment.Reference
		}
		if payment.Receipt != nil && payment.Receipt.Number != nil {
			item["receipt"] = *payment.Receipt.Number
		}
		if payment.Invoice != nil && payment.Invoice.Number != nil {
			item["invoiceNumber"] = *payment.Invoice.Number
		}
		payments = append(payments, item)
	}

	monthStart := time.Date(time.Now().Year(), time.Now().Month(), 1, 0, 0, 0, 0, time.UTC)
	monthQuery := model.Query[models.StudentPayment]().WhereEq("school_id", school.ID).Where("paid_on", ">=", date.Of(monthStart))
	monthTotal, err := monthQuery.Sum[numeric.Decimal](r, "amount")
	if err != nil {
		return web.Fail(err)
	}
	monthCount, err := monthQuery.Count(r)
	if err != nil {
		return web.Fail(err)
	}

	byMethod := make([]inertia.Props, 0, len(paymentMethods))
	for _, method := range paymentMethods {
		count, err := model.Query[models.StudentPayment]().WhereEq("school_id", school.ID).WhereEq("method", method).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		byMethod = append(byMethod, inertia.Props{"method": method, "count": count})
	}

	return inertia.Render("School/Admin/Finance/Payments/Index", inertia.Props{
		"payments": payments,
		"methods":  paymentMethods,
		"filters":  inertia.Props{"method": params.Method, "search": params.Search},
		"pagination": inertia.Props{
			"page": page, "perPage": perPage, "total": total, "lastPage": lastPage,
		},
		"stats": inertia.Props{
			"monthTotal": monthTotal.String(),
			"monthCount": monthCount,
			"byMethod":   byMethod,
		},
	})
}
