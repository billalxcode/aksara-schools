import { Head, Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { InvoiceFormDialog } from '@/components/school/invoice-form-dialog';
import { InvoiceStatusBadge } from '@/components/school/invoice-status-badge';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { BanknoteUndoIcon, CheckCircleIcon, PlusIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { FeeTypeOption, InvoiceRow, StudentOption, TermOption } from '@/types/school';
import { rupiah } from '@/utils/finance';

interface InvoicesIndexProps extends SharedProps {
    invoices: InvoiceRow[];
    students: StudentOption[];
    feeTypes: FeeTypeOption[];
    years: { id: number; label: string }[];
    terms: TermOption[];
    filters: { status: string; search: string };
    pagination: { page: number; perPage: number; total: number; lastPage: number };
    stats: { outstanding: string; overdue: number; aging: number[]; count: number };
}

const agingLabels = ['Belum jatuh tempo', '1-30 hari', '31-60 hari', '61-90 hari', '>90 hari'];
const selectClass =
    'h-10 rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

export default function InvoicesIndex() {
    const { props } = usePage<InvoicesIndexProps>();
    const { invoices, students, feeTypes, years, terms, filters, pagination, stats } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;
    const error = typeof props.error === 'string' ? props.error : null;

    const [search, setSearch] = useState(filters.search ?? '');
    const [dialogOpen, setDialogOpen] = useState(false);

    const visit = (page: number, overrides: { status?: string; search?: string } = {}) =>
        router.get(
            '/school/invoices',
            { status: overrides.status ?? filters.status, search: overrides.search ?? search, page },
            { preserveState: true, replace: true },
        );

    const agingMax = Math.max(...stats.aging, 1);
    const statCards = [
        { label: 'Outstanding', value: rupiah(stats.outstanding) },
        { label: 'Lewat jatuh tempo', value: String(stats.overdue) },
        { label: 'Tagihan aktif', value: String(stats.count) },
    ];

    return (
        <SchoolAdminLayout>
            <Head title="Keuangan" />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
                    <div>
                        <h2 className="text-2xl font-semibold text-gray-800">Tagihan Siswa</h2>
                        <p className="mt-1 text-sm text-gray-500">
                            Buat, terbitkan, dan catat pembayaran tagihan sekolah.
                        </p>
                    </div>
                    <Button onClick={() => setDialogOpen(true)} disabled={students.length === 0}>
                        <PlusIcon className="size-4" />
                        Buat tagihan
                    </Button>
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

                <div className="grid gap-4 xl:grid-cols-4">
                    {statCards.map((card) => (
                        <Card key={card.label}>
                            <CardContent className="flex items-center justify-between gap-3 p-5">
                                <div>
                                    <p className="text-sm text-gray-500">{card.label}</p>
                                    <p className="mt-1 text-2xl font-semibold text-gray-800">{card.value}</p>
                                </div>
                                <span className="flex size-10 items-center justify-center rounded-lg bg-brand-50 text-brand-500">
                                    <BanknoteUndoIcon className="size-5" />
                                </span>
                            </CardContent>
                        </Card>
                    ))}
                    <Card>
                        <CardHeader className="pb-2">
                            <CardTitle className="text-sm">Umur piutang</CardTitle>
                        </CardHeader>
                        <CardContent className="space-y-2">
                            {stats.aging.map((value, index) => (
                                <div key={agingLabels[index]}>
                                    <div className="flex justify-between text-xs text-gray-500">
                                        <span>{agingLabels[index]}</span>
                                        <span className="font-medium text-gray-700">{value}</span>
                                    </div>
                                    <div className="mt-0.5 h-1.5 overflow-hidden rounded-full bg-gray-100">
                                        <div
                                            className="h-full rounded-full bg-brand-500"
                                            style={{ width: `${(value / agingMax) * 100}%` }}
                                        />
                                    </div>
                                </div>
                            ))}
                        </CardContent>
                    </Card>
                </div>

                <Card>
                    <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                        <div>
                            <CardTitle>Daftar tagihan</CardTitle>
                            <CardDescription>{pagination.total} tagihan ditemukan</CardDescription>
                        </div>
                        <form
                            className="flex flex-col gap-2 sm:flex-row"
                            onSubmit={(event) => {
                                event.preventDefault();
                                visit(1);
                            }}
                        >
                            <select
                                className={selectClass}
                                value={filters.status}
                                onChange={(event) => visit(1, { status: event.target.value })}
                                aria-label="Filter status"
                            >
                                <option value="">Semua status</option>
                                <option value="draft">Draft</option>
                                <option value="issued">Terbit</option>
                                <option value="paid">Lunas</option>
                                <option value="cancelled">Batal</option>
                            </select>
                            <Input
                                placeholder="Cari nomor tagihan..."
                                value={search}
                                onChange={(event) => setSearch(event.target.value)}
                            />
                            <Button type="submit" variant="outline">
                                Cari
                            </Button>
                        </form>
                    </CardHeader>
                    <CardContent>
                        <div className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow className="border-b border-gray-100">
                                        {[
                                            'Nomor',
                                            'Siswa',
                                            'Total',
                                            'Terbayar',
                                            'Sisa',
                                            'Status',
                                            'Jatuh tempo',
                                            '',
                                        ].map((label, index) => (
                                            <TableCell
                                                key={index}
                                                isHeader
                                                className="py-3 text-left text-xs font-medium uppercase text-gray-500"
                                            >
                                                {label}
                                            </TableCell>
                                        ))}
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {invoices.length === 0 ? (
                                        <TableRow>
                                            <TableCell className="py-10 text-center text-sm text-gray-500" colSpan={8}>
                                                Belum ada tagihan.
                                            </TableCell>
                                        </TableRow>
                                    ) : (
                                        invoices.map((invoice) => (
                                            <TableRow
                                                key={invoice.id}
                                                className="border-b border-gray-50 last:border-0"
                                            >
                                                <TableCell className="py-3 text-sm font-medium text-gray-800">
                                                    {invoice.number ?? `#${invoice.id}`}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-700">
                                                    {invoice.student ?? '-'}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {rupiah(invoice.total)}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {rupiah(invoice.paid)}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm font-medium text-gray-800">
                                                    {rupiah(invoice.balance)}
                                                </TableCell>
                                                <TableCell className="py-3">
                                                    <InvoiceStatusBadge status={invoice.status} />
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {invoice.dueOn}
                                                </TableCell>
                                                <TableCell className="py-3">
                                                    <Link
                                                        href={`/school/invoices/${invoice.id}`}
                                                        className="inline-flex h-8 items-center rounded-lg border border-gray-300 px-3 text-xs font-medium text-gray-700 hover:bg-gray-50"
                                                    >
                                                        Detail
                                                    </Link>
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

            <InvoiceFormDialog
                open={dialogOpen}
                onOpenChange={setDialogOpen}
                students={students}
                feeTypes={feeTypes}
                years={years}
                terms={terms}
            />
        </SchoolAdminLayout>
    );
}
