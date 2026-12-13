package finance

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/modules/finance/models"
	"app/modules/platform"
)

const (
	// PermissionPaymentsView guards reading student payments.
	PermissionPaymentsView = "finance.payments.view"
	// PermissionPaymentsManage guards recording student payments.
	PermissionPaymentsManage = "finance.payments.manage"
)

// PaymentInput describes one manual payment.
type PaymentInput struct {
	InvoiceID  int64
	Amount     numeric.Decimal
	Method     models.PaymentMethod
	Reference  string
	PaidOn     date.Date
	Notes      string
	RecordedBy *int64
}

// RecordStudentPayment stores a payment, updates the invoice, and creates its
// receipt in one transaction.
func RecordStudentPayment(ctx context.Context, in PaymentInput) (*models.StudentPayment, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	invoice, err := model.Query[models.StudentInvoice]().WhereEq("id", in.InvoiceID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Invoice tidak ditemukan.")
		}

		return nil, err
	}
	if invoice.Status != models.InvoiceStatusIssued {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Invoice tidak dapat dibayar.")
	}

	remaining := invoice.Total.Sub(invoice.PaidAmount)
	if in.Amount.Sign() <= 0 || in.Amount.Cmp(remaining) > 0 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Jumlah pembayaran melebihi sisa tagihan atau tidak valid.")
	}

	method := in.Method
	if method == "" {
		method = models.PaymentMethodCash
	}
	if !method.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Metode pembayaran tidak valid.")
	}

	paidOn := in.PaidOn
	if paidOn.IsZero() {
		paidOn = date.Of(date.Now(ctx))
	}
	if paidOn.After(date.Of(date.Now(ctx))) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal pembayaran tidak boleh di masa depan.")
	}

	reference, err := optionalPaymentText(in.Reference, 100, "Referensi")
	if err != nil {
		return nil, err
	}
	notes, err := optionalPaymentText(in.Notes, 255, "Catatan")
	if err != nil {
		return nil, err
	}

	var payment *models.StudentPayment
	err = db.Transaction(ctx, func(ctx context.Context) error {
		payment = &models.StudentPayment{
			SchoolID:   schoolID,
			InvoiceID:  invoice.ID,
			StudentID:  invoice.StudentID,
			Amount:     in.Amount,
			Method:     method,
			Reference:  reference,
			PaidOn:     paidOn,
			Notes:      notes,
			RecordedBy: in.RecordedBy,
		}
		if err := model.Create(ctx, payment); err != nil {
			return err
		}

		paid := invoice.PaidAmount.Add(in.Amount)
		values := db.Values{"paid_amount": paid}
		if paid.Equal(invoice.Total) {
			values["status"] = models.InvoiceStatusPaid
		}
		if err := model.Update(ctx, &invoice, values); err != nil {
			return err
		}

		receipt := &models.StudentReceipt{SchoolID: schoolID, PaymentID: payment.ID, IssuedOn: paidOn}
		if err := model.Create(ctx, receipt); err != nil {
			return err
		}

		number := fmt.Sprintf("RCP-%d-%06d", paidOn.Year, receipt.ID)

		return model.Update(ctx, receipt, db.Values{"number": number})
	})
	if err != nil {
		return nil, err
	}

	return payment, nil
}

// StudentPayments lists one invoice's payments.
func StudentPayments(ctx context.Context, invoiceID int64) ([]models.StudentPayment, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	if _, err := model.Query[models.StudentInvoice]().WhereEq("id", invoiceID).WhereEq("school_id", schoolID).First(ctx); err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Invoice tidak ditemukan.")
		}

		return nil, err
	}

	return model.Query[models.StudentPayment]().WhereEq("invoice_id", invoiceID).OrderBy("id").Get(ctx)
}

func optionalPaymentText(value string, max int, label string) (*string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	if len(value) > max {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "%s maksimal %d karakter.", label, max)
	}

	return &value, nil
}
