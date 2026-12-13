package finance

import (
	"context"

	laravel "go.laravel.com"

	"app/modules/finance/database/migrations"
	"app/modules/finance/database/seeders"
	"app/modules/moduleapi"
)

type Module struct{}

func New() *Module {
	return &Module{}
}

func (*Module) Metadata() moduleapi.Metadata {
	return moduleapi.Metadata{
		Key:               "finance",
		Name:              "Keuangan",
		Description:       "Biaya, tagihan, pembayaran, beasiswa, payroll, pengeluaran, pengadaan, dan akuntansi.",
		Version:           "1",
		Tier:              moduleapi.TierDomain,
		Required:          false,
		Dependencies:      []string{"platform", "identity", "academics", "people", "documents"},
		RouteNamePrefix:   "finance.",
		FrontendNamespace: "finance",
		DataPolicy:        moduleapi.DataBlocked,
		PermissionKeys:    []string{PermissionInvoicesView, PermissionInvoicesManage, PermissionPaymentsView, PermissionPaymentsManage, PermissionScholarshipsView, PermissionScholarshipsManage, PermissionPayrollView, PermissionPayrollManage, PermissionExpensesView, PermissionExpensesManage, PermissionAccountingView, PermissionAccountingManage},
		Tables:            []string{"student_fee_types", "student_invoices", "student_invoice_lines", "student_payments", "student_receipts", "scholarship_programs", "scholarship_awards", "payroll_runs", "payroll_items", "vendors", "expenses", "accounting_accounts", "journal_entries", "journal_lines"},
	}
}

func (m *Module) Register(app *laravel.Registrar) error {
	app.Services(m)
	app.Migrations(migrations.All...)
	app.Seeders(seeders.All...)

	return nil
}

func From(ctx context.Context) *Module {
	return laravel.ServicesOf[*Module](ctx)
}
