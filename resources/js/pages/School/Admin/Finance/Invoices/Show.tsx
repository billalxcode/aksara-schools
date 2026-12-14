import { Head, router, useForm, usePage } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';

import { InvoiceStatusBadge } from '@/components/school/invoice-status-badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { ArrowLeftIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { InvoiceLineRow, InvoicePaymentRow } from '@/types/school';
import { methodLabel, rupiah } from '@/utils/finance';

interface InvoiceShowProps extends SharedProps {
    invoice: {
        id: number;
        number: string;
        student: string;
        status: string;
        issuedOn: string;
        dueOn: string;
        total: string;
        paid: string;
        balance: string;
        term: string;
        year: string;
    };
    lines: InvoiceLineRow[];
    payments: InvoicePaymentRow[];
    paymentMethods: string[];
}

const selectClass =
    'h-10 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

export default function InvoiceShow() {
    const { props } = usePage<InvoiceShowProps>();
    const { invoice, lines, payments, paymentMethods } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;
    const error = typeof props.error === 'string' ? props.error : null;

    const [payOpen, setPayOpen] = useState(false);
    const payment = useForm({
        amount: '',
        method: 'cash',
        reference: '',
        paid_on: new Date().toISOString().slice(0, 10),
        notes: '',
    });

    const openPayment = () => {
        payment.setData('amount', invoice.balance);
        setPayOpen(true);
    };

    const submitPayment = (event: FormEvent) => {
        event.preventDefault();
        payment.post(`/school/invoices/${invoice.id}/payments`, {
            preserveScroll: true,
            onSuccess: () => {
                setPayOpen(false);
                payment.reset();
            },
        });
    };

    return (
        <SchoolAdminLayout>
            <Head title={`Tagihan ${invoice.number || invoice.id}`} />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
                    <div className="flex items-center gap-3">
                        <Button
                            variant="outline"
                            size="icon"
                            onClick={() => router.visit('/school/invoices')}
                            aria-label="Kembali"
                        >
                            <ArrowLeftIcon className="size-4" />
                        </Button>
                        <div>
                            <h2 className="text-2xl font-semibold text-gray-800">
                                {invoice.number || `Tagihan #${invoice.id}`}
                            </h2>
                            <p className="mt-1 text-sm text-gray-500">
                                {invoice.student} · {invoice.year} {invoice.term ? `· ${invoice.term}` : ''}
                            </p>
                        </div>
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                        <InvoiceStatusBadge status={invoice.status} />
                        {invoice.status === 'draft' && (
                            <Button
                                size="sm"
                                onClick={() =>
                                    router.post(`/school/invoices/${invoice.id}/issue`, {}, { preserveScroll: true })
                                }
                            >
                                Terbitkan
                            </Button>
                        )}
                        {(invoice.status === 'draft' || invoice.status === 'issued') && (
                            <Button
                                size="sm"
                                variant="outline"
                                onClick={() =>
                                    router.post(`/school/invoices/${invoice.id}/cancel`, {}, { preserveScroll: true })
                                }
                            >
                                Batalkan
                            </Button>
                        )}
                        {invoice.status === 'issued' && Number(invoice.balance) > 0 && (
                            <Button size="sm" variant="outline" onClick={openPayment}>
                                Catat pembayaran
                            </Button>
                        )}
                    </div>
                </div>

                {flashStatus && (
                    <div className="rounded-lg bg-green-50 px-4 py-3 text-sm text-green-700" role="status">
                        {flashStatus}
                    </div>
                )}
                {error && (
                    <div className="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-700" role="alert">
                        {error}
                    </div>
                )}

                <div className="grid gap-4 sm:grid-cols-3">
                    {[
                        { label: 'Total', value: rupiah(invoice.total) },
                        { label: 'Terbayar', value: rupiah(invoice.paid) },
                        { label: 'Sisa', value: rupiah(invoice.balance) },
                    ].map((card) => (
                        <Card key={card.label}>
                            <CardContent className="p-5">
                                <p className="text-sm text-gray-500">{card.label}</p>
                                <p className="mt-1 text-xl font-semibold text-gray-800">{card.value}</p>
                            </CardContent>
                        </Card>
                    ))}
                </div>

                <div className="grid gap-4 xl:grid-cols-2">
                    <Card>
                        <CardHeader>
                            <CardTitle>Rincian biaya</CardTitle>
                            <CardDescription>
                                Terbit {invoice.issuedOn} · jatuh tempo {invoice.dueOn}
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            <Table>
                                <TableHeader>
                                    <TableRow className="border-b border-gray-100">
                                        <TableCell isHeader className="py-2 text-left text-xs uppercase text-gray-500">
                                            Deskripsi
                                        </TableCell>
                                        <TableCell isHeader className="py-2 text-right text-xs uppercase text-gray-500">
                                            Nominal
                                        </TableCell>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {lines.map((line) => (
                                        <TableRow key={line.id} className="border-b border-gray-50 last:border-0">
                                            <TableCell className="py-2 text-sm text-gray-700">
                                                {line.description}
                                            </TableCell>
                                            <TableCell className="py-2 text-right text-sm text-gray-700">
                                                {rupiah(line.amount)}
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Pembayaran</CardTitle>
                            <CardDescription>{payments.length} pembayaran tercatat</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {payments.length === 0 ? (
                                <p className="py-6 text-center text-sm text-gray-500">Belum ada pembayaran.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow className="border-b border-gray-100">
                                            {['Kuitansi', 'Metode', 'Tanggal', 'Jumlah'].map((label) => (
                                                <TableCell
                                                    key={label}
                                                    isHeader
                                                    className="py-2 text-left text-xs uppercase text-gray-500"
                                                >
                                                    {label}
                                                </TableCell>
                                            ))}
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {payments.map((item) => (
                                            <TableRow key={item.id} className="border-b border-gray-50 last:border-0">
                                                <TableCell className="py-2 text-sm text-gray-700">
                                                    {item.receipt ?? '-'}
                                                </TableCell>
                                                <TableCell className="py-2 text-sm text-gray-600">
                                                    {methodLabel(item.method)}
                                                </TableCell>
                                                <TableCell className="py-2 text-sm text-gray-600">
                                                    {item.paidOn}
                                                </TableCell>
                                                <TableCell className="py-2 text-sm font-medium text-gray-800">
                                                    {rupiah(item.amount)}
                                                </TableCell>
                                            </TableRow>
                                        ))}
                                    </TableBody>
                                </Table>
                            )}
                        </CardContent>
                    </Card>
                </div>
            </div>

            <Dialog open={payOpen} onOpenChange={setPayOpen}>
                <DialogContent className="max-w-md">
                    <DialogHeader>
                        <DialogTitle>Catat pembayaran</DialogTitle>
                        <DialogDescription>Sisa tagihan {rupiah(invoice.balance)}.</DialogDescription>
                    </DialogHeader>

                    <form onSubmit={submitPayment} className="space-y-4">
                        <div className="space-y-1.5">
                            <Label htmlFor="payment-amount">Jumlah</Label>
                            <Input
                                id="payment-amount"
                                type="number"
                                min={0}
                                step="0.01"
                                value={payment.data.amount}
                                onChange={(event) => payment.setData('amount', event.target.value)}
                            />
                            {payment.errors.amount && <p className="text-sm text-red-500">{payment.errors.amount}</p>}
                        </div>

                        <div className="grid gap-4 sm:grid-cols-2">
                            <div className="space-y-1.5">
                                <Label htmlFor="payment-method">Metode</Label>
                                <select
                                    id="payment-method"
                                    className={selectClass}
                                    value={payment.data.method}
                                    onChange={(event) => payment.setData('method', event.target.value)}
                                >
                                    {paymentMethods.map((method) => (
                                        <option key={method} value={method}>
                                            {methodLabel(method)}
                                        </option>
                                    ))}
                                </select>
                                {payment.errors.method && (
                                    <p className="text-sm text-red-500">{payment.errors.method}</p>
                                )}
                            </div>

                            <div className="space-y-1.5">
                                <Label htmlFor="payment-date">Tanggal</Label>
                                <Input
                                    id="payment-date"
                                    type="date"
                                    value={payment.data.paid_on}
                                    onChange={(event) => payment.setData('paid_on', event.target.value)}
                                />
                                {payment.errors.paid_on && (
                                    <p className="text-sm text-red-500">{payment.errors.paid_on}</p>
                                )}
                            </div>
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="payment-reference">Referensi</Label>
                            <Input
                                id="payment-reference"
                                value={payment.data.reference}
                                onChange={(event) => payment.setData('reference', event.target.value)}
                                placeholder="No. transfer / bukti"
                            />
                            {payment.errors.reference && (
                                <p className="text-sm text-red-500">{payment.errors.reference}</p>
                            )}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="payment-notes">Catatan</Label>
                            <Input
                                id="payment-notes"
                                value={payment.data.notes}
                                onChange={(event) => payment.setData('notes', event.target.value)}
                            />
                            {payment.errors.notes && <p className="text-sm text-red-500">{payment.errors.notes}</p>}
                        </div>

                        <DialogFooter>
                            <Button type="button" variant="outline" onClick={() => setPayOpen(false)}>
                                Batal
                            </Button>
                            <Button type="submit" disabled={payment.processing}>
                                Simpan pembayaran
                            </Button>
                        </DialogFooter>
                    </form>
                </DialogContent>
            </Dialog>
        </SchoolAdminLayout>
    );
}
