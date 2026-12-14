import { Head, Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { BanknoteUndoIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { PaymentRow } from '@/types/school';
import { methodLabel, rupiah } from '@/utils/finance';

interface PaymentsIndexProps extends SharedProps {
    payments: PaymentRow[];
    methods: string[];
    filters: { method: string; search: string };
    pagination: { page: number; perPage: number; total: number; lastPage: number };
    stats: { monthTotal: string; monthCount: number; byMethod: { method: string; count: number }[] };
}

const selectClass =
    'h-10 rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

export default function PaymentsIndex() {
    const { props } = usePage<PaymentsIndexProps>();
    const { payments, methods, filters, pagination, stats } = props;

    const [search, setSearch] = useState(filters.search ?? '');

    const visit = (page: number, overrides: { method?: string; search?: string } = {}) =>
        router.get(
            '/school/payments',
            { method: overrides.method ?? filters.method, search: overrides.search ?? search, page },
            { preserveState: true, replace: true },
        );

    const methodMax = Math.max(...stats.byMethod.map((row) => row.count), 1);

    return (
        <SchoolAdminLayout>
            <Head title="Keuangan" />

            <div className="flex flex-col gap-6">
                <div>
                    <h2 className="text-2xl font-semibold text-gray-800">Pembayaran</h2>
                    <p className="mt-1 text-sm text-gray-500">
                        Semua pembayaran tagihan yang tercatat pada sekolah ini.
                    </p>
                </div>

                <div className="grid gap-4 xl:grid-cols-4">
                    <Card>
                        <CardContent className="flex items-center justify-between gap-3 p-5">
                            <div>
                                <p className="text-sm text-gray-500">Penerimaan bulan ini</p>
                                <p className="mt-1 text-2xl font-semibold text-gray-800">{rupiah(stats.monthTotal)}</p>
                            </div>
                            <span className="flex size-10 items-center justify-center rounded-lg bg-brand-50 text-brand-500">
                                <BanknoteUndoIcon className="size-5" />
                            </span>
                        </CardContent>
                    </Card>
                    <Card>
                        <CardContent className="p-5">
                            <p className="text-sm text-gray-500">Transaksi bulan ini</p>
                            <p className="mt-1 text-2xl font-semibold text-gray-800">{stats.monthCount}</p>
                        </CardContent>
                    </Card>
                    <Card className="xl:col-span-2">
                        <CardHeader className="pb-2">
                            <CardTitle className="text-sm">Per metode</CardTitle>
                            <CardDescription>Jumlah transaksi sepanjang waktu</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-2">
                            {stats.byMethod.map((row) => (
                                <div key={row.method}>
                                    <div className="flex justify-between text-xs text-gray-500">
                                        <span>{methodLabel(row.method)}</span>
                                        <span className="font-medium text-gray-700">{row.count}</span>
                                    </div>
                                    <div className="mt-0.5 h-1.5 overflow-hidden rounded-full bg-gray-100">
                                        <div
                                            className="h-full rounded-full bg-brand-500"
                                            style={{ width: `${(row.count / methodMax) * 100}%` }}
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
                            <CardTitle>Riwayat pembayaran</CardTitle>
                            <CardDescription>{pagination.total} transaksi</CardDescription>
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
                                value={filters.method}
                                onChange={(event) => visit(1, { method: event.target.value })}
                                aria-label="Filter metode"
                            >
                                <option value="">Semua metode</option>
                                {methods.map((method) => (
                                    <option key={method} value={method}>
                                        {methodLabel(method)}
                                    </option>
                                ))}
                            </select>
                            <Input
                                placeholder="Cari referensi..."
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
                                        {['Kuitansi', 'Tagihan', 'Jumlah', 'Metode', 'Referensi', 'Tanggal', ''].map(
                                            (label, index) => (
                                                <TableCell
                                                    key={index}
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
                                    {payments.length === 0 ? (
                                        <TableRow>
                                            <TableCell className="py-10 text-center text-sm text-gray-500" colSpan={7}>
                                                Belum ada pembayaran.
                                            </TableCell>
                                        </TableRow>
                                    ) : (
                                        payments.map((payment) => (
                                            <TableRow
                                                key={payment.id}
                                                className="border-b border-gray-50 last:border-0"
                                            >
                                                <TableCell className="py-3">
                                                    <Badge color="gray" variant="light" size="sm">
                                                        {payment.receipt ?? '-'}
                                                    </Badge>
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-700">
                                                    {payment.invoiceNumber ?? `#${payment.invoiceId}`}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm font-medium text-gray-800">
                                                    {rupiah(payment.amount)}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {methodLabel(payment.method)}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-500">
                                                    {payment.reference ?? '-'}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {payment.paidOn}
                                                </TableCell>
                                                <TableCell className="py-3">
                                                    <Link
                                                        href={`/school/invoices/${payment.invoiceId}`}
                                                        className="inline-flex h-8 items-center rounded-lg border border-gray-300 px-3 text-xs font-medium text-gray-700 hover:bg-gray-50"
                                                    >
                                                        Invoice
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
        </SchoolAdminLayout>
    );
}
