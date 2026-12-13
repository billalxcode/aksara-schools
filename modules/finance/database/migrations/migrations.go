package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_15_006200_finance_create_student_fee_types_table", Run: createStudentFeeTypesTable},
	{Name: "2026_12_15_006210_finance_create_student_invoices_table", Run: createStudentInvoicesTable},
	{Name: "2026_12_15_006220_finance_create_student_invoice_lines_table", Run: createStudentInvoiceLinesTable},
	{Name: "2026_12_15_006300_finance_create_student_payments_table", Run: createStudentPaymentsTable},
	{Name: "2026_12_15_006310_finance_create_student_receipts_table", Run: createStudentReceiptsTable},
	{Name: "2026_12_15_006400_finance_create_scholarship_programs_table", Run: createScholarshipProgramsTable},
	{Name: "2026_12_15_006410_finance_create_scholarship_awards_table", Run: createScholarshipAwardsTable},
	{Name: "2026_12_15_006500_finance_create_payroll_runs_table", Run: createPayrollRunsTable},
	{Name: "2026_12_15_006510_finance_create_payroll_items_table", Run: createPayrollItemsTable},
}
