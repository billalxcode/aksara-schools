import { Head, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { ExpenseDialog, VendorDialog } from '@/components/school/expense-dialogs';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { CheckCircleIcon, PlusIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { ExpenseRow, VendorRow } from '@/types/school';
import { rupiah } from '@/utils/finance';

interface ExpensesIndexProps extends SharedProps {
    expenses: ExpenseRow[];
    vendors: VendorRow[];
    filters: { status: string };
    pagination: { page: number; perPage: number; total: number; lastPage: number };
    stats: { monthTotal: string; pending: number; approved: number; paid: number };
}

const statusBadge = (status: string) => {
    switch (status) {
        case 'approved':
            return (
                <Badge color="info" variant="light" size="sm">
                    Disetujui
                </Badge>
            );
        case 'paid':
            return (
                <Badge color="success" variant="light" size="sm">
                    Dibayar
                </Badge>
            );
        case 'cancelled':
            return (
                <Badge color="gray" variant="light" size="sm">
                    Batal
                </Badge>
            );
        default:
            return (
                <Badge color="warning" variant="light" size="sm">
                    Draft
                </Badge>
            );
    }
};

export default function ExpensesIndex() {
    const { props } = usePage<ExpensesIndexProps>();
    const { expenses, vendors, filters, pagination, stats } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;
    const error = typeof props.error === 'string' ? props.error : null;

    const [vendorOpen, setVendorOpen] = useState(false);
    const [expenseOpen, setExpenseOpen] = useState(false);

    const visit = (page: number, status = filters.status) =>
        router.get('/school/expenses', { status, page }, { preserveState: true, replace: true });

    const statCards = [
        { label: 'Pengeluaran bulan ini', value: rupiah(stats.monthTotal) },
        { label: 'Menunggu approval', value: String(stats.pending) },
        { label: 'Disetujui', value: String(stats.approved) },
        { label: 'Dibayar', value: String(stats.paid) },
    ];

    return (
        <SchoolAdminLayout>
            <Head title="Keuangan" />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
                    <div>
                        <h2 className="text-2xl font-semibold text-gray-800">Pengeluaran & Vendor</h2>
                        <p className="mt-1 text-sm text-gray-500">Catat pengeluaran sekolah dan kelola pemasok.</p>
                    </div>
                    <div className="flex flex-wrap gap-2">
                        <Button variant="outline" onClick={() => setVendorOpen(true)}>
                            <PlusIcon className="size-4" />
                            Tambah vendor
                        </Button>
                        <Button onClick={() => setExpenseOpen(true)}>
                            <PlusIcon className="size-4" />
                            Buat pengeluaran
                        </Button>
                    </div>
                </div>

                {flashStatus && (
                    <Alert variant="success">
                        <CheckCircleIcon />
                        <AlertTitle>Berhasil</AlertTitle>
                        <AlertDescription>{flashStatus}</AlertDescription>
                    </Alert>
                )}
                {error && (
                    <Alert variant="destructive">
                        <AlertTitle>Tidak dapat diproses</AlertTitle>
                        <AlertDescription>{error}</AlertDescription>
                    </Alert>
                )}

                <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
                    {statCards.map((card) => (
                        <Card key={card.label}>
                            <CardContent className="p-5">
                                <p className="text-sm text-gray-500">{card.label}</p>
                                <p className="mt-1 text-2xl font-semibold text-gray-800">{card.value}</p>
                            </CardContent>
                        </Card>
                    ))}
                </div>

                <div className="grid gap-4 xl:grid-cols-3">
                    <Card>
                        <CardHeader>
                            <CardTitle>Vendor</CardTitle>
                            <CardDescription>{vendors.length} pemasok terdaftar</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-2">
                            {vendors.length === 0 ? (
                                <p className="text-sm text-gray-500">Belum ada vendor.</p>
                            ) : (
                                vendors.map((vendor) => (
                                    <div key={vendor.id} className="rounded-lg border border-gray-100 p-3">
                                        <div className="flex items-center justify-between gap-2">
                                            <p className="text-sm font-medium text-gray-800">{vendor.name}</p>
                                            <Badge color="gray" variant="light" size="sm">
                                                {vendor.code}
                                            </Badge>
                                        </div>
                                        <p className="mt-1 text-xs text-gray-500">
                                            {vendor.phone ?? vendor.email ?? 'Tanpa kontak'}
                                        </p>
                                    </div>
                                ))
                            )}
                        </CardContent>
                    </Card>

                    <Card className="xl:col-span-2">
                        <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                            <div>
                                <CardTitle>Pengeluaran</CardTitle>
                                <CardDescription>{pagination.total} catatan</CardDescription>
                            </div>
                            <select
                                className="h-10 rounded-[10px] border border-gray-300 bg-white px-3 text-sm"
                                value={filters.status}
                                onChange={(event) => visit(1, event.target.value)}
                                aria-label="Filter status"
                            >
                                <option value="">Semua status</option>
                                <option value="draft">Draft</option>
                                <option value="approved">Disetujui</option>
                                <option value="paid">Dibayar</option>
                                <option value="cancelled">Batal</option>
                            </select>
                        </CardHeader>
                        <CardContent>
                            <div className="overflow-x-auto">
                                <Table>
                                    <TableHeader>
                                        <TableRow className="border-b border-gray-100">
                                            {['Deskripsi', 'Vendor', 'Nominal', 'Tanggal', 'Status', 'Aksi'].map(
                                                (label) => (
                                                    <TableCell
                                                        key={label}
                                                        isHeader
                                                        className="py-3 text-left text-xs font-medium uppercase text-gray-500"
                                                    >
                                                        {label}
                                                    </TableCell>
                                                ),
                                            )}
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {expenses.length === 0 ? (
                                            <TableRow>
                                                <TableCell
                                                    className="py-10 text-center text-sm text-gray-500"
                                                    colSpan={6}
                                                >
                                                    Belum ada pengeluaran.
                                                </TableCell>
                                            </TableRow>
                                        ) : (
                                            expenses.map((expense) => (
                                                <TableRow
                                                    key={expense.id}
                                                    className="border-b border-gray-50 last:border-0"
                                                >
                                                    <TableCell className="py-3">
                                                        <p className="text-sm font-medium text-gray-800">
                                                            {expense.description}
                                                        </p>
                                                        <p className="text-xs text-gray-500">
                                                            {expense.category ?? '-'}
                                                        </p>
                                                    </TableCell>
                                                    <TableCell className="py-3 text-sm text-gray-600">
                                                        {expense.vendor ?? '-'}
                                                    </TableCell>
                                                    <TableCell className="py-3 text-sm font-medium text-gray-800">
                                                        {rupiah(expense.amount)}
                                                    </TableCell>
                                                    <TableCell className="py-3 text-sm text-gray-600">
                                                        {expense.expenseDate}
                                                    </TableCell>
                                                    <TableCell className="py-3">
                                                        {statusBadge(expense.status)}
                                                    </TableCell>
                                                    <TableCell className="py-3">
                                                        <div className="flex flex-wrap gap-1">
                                                            {expense.status === 'draft' && (
                                                                <Button
                                                                    size="sm"
                                                                    variant="outline"
                                                                    onClick={() =>
                                                                        router.post(
                                                                            `/school/expenses/${expense.id}/approve`,
                                                                            {},
                                                                            { preserveScroll: true },
                                                                        )
                                                                    }
                                                                >
                                                                    Setujui
                                                                </Button>
                                                            )}
                                                            {expense.status === 'approved' && (
                                                                <Button
                                                                    size="sm"
                                                                    onClick={() =>
                                                                        router.post(
                                                                            `/school/expenses/${expense.id}/pay`,
                                                                            {},
                                                                            { preserveScroll: true },
                                                                        )
                                                                    }
                                                                >
                                                                    Bayar
                                                                </Button>
                                                            )}
                                                            {(expense.status === 'draft' ||
                                                                expense.status === 'approved') && (
                                                                <Button
                                                                    size="sm"
                                                                    variant="ghost"
                                                                    onClick={() =>
                                                                        router.post(
                                                                            `/school/expenses/${expense.id}/cancel`,
                                                                            {},
                                                                            { preserveScroll: true },
                                                                        )
                                                                    }
                                                                >
                                                                    Batalkan
                                                                </Button>
                                                            )}
                                                        </div>
                                                    </TableCell>
                                                </TableRow>
                                            ))
                                        )}
                                    </TableBody>
                                </Table>
                            </div>

                            <div className="mt-4 flex items-center justify-between gap-3">
                                <p className="text-xs text-gray-500">
                                    Halaman {pagination.page} dari {pagination.lastPage}
                                </p>
                                <div className="flex gap-2">
                                    <Button
                                        variant="outline"
                                        size="sm"
                                        disabled={pagination.page <= 1}
                                        onClick={() => visit(pagination.page - 1)}
                                    >
                                        Sebelumnya
                                    </Button>
                                    <Button
                                        variant="outline"
                                        size="sm"
                                        disabled={pagination.page >= pagination.lastPage}
                                        onClick={() => visit(pagination.page + 1)}
                                    >
                                        Berikutnya
                                    </Button>
                                </div>
                            </div>
                        </CardContent>
                    </Card>
                </div>
            </div>

            <VendorDialog open={vendorOpen} onOpenChange={setVendorOpen} />
            <ExpenseDialog open={expenseOpen} onOpenChange={setExpenseOpen} vendors={vendors} />
        </SchoolAdminLayout>
    );
}
