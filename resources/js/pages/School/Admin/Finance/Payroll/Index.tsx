import { Head, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { PayrollItemDialog, PayrollRunDialog } from '@/components/school/payroll-dialogs';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { CheckCircleIcon, PlusIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { PayrollRunDetail, PayrollRunRow, PersonOption } from '@/types/school';
import { rupiah } from '@/utils/finance';

interface PayrollIndexProps extends SharedProps {
    runs: PayrollRunRow[];
    run?: PayrollRunDetail | null;
    teachers: PersonOption[];
    staff: PersonOption[];
    filters: { runId: number };
    stats: { runs: number; draft: number; processed: number; paid: number };
}

const statusBadge = (status: string) => {
    switch (status) {
        case 'processed':
            return (
                <Badge color="info" variant="light" size="sm">
                    Diproses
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

export default function PayrollIndex() {
    const { props } = usePage<PayrollIndexProps>();
    const { runs, run, teachers, staff } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;
    const error = typeof props.error === 'string' ? props.error : null;

    const [runOpen, setRunOpen] = useState(false);
    const [itemOpen, setItemOpen] = useState(false);

    const statCards = [
        { label: 'Periode', value: props.stats.runs },
        { label: 'Draft', value: props.stats.draft },
        { label: 'Diproses', value: props.stats.processed },
        { label: 'Dibayar', value: props.stats.paid },
    ];

    return (
        <SchoolAdminLayout>
            <Head title="Keuangan" />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
                    <div>
                        <h2 className="text-2xl font-semibold text-gray-800">Payroll</h2>
                        <p className="mt-1 text-sm text-gray-500">Gaji guru dan staff per periode.</p>
                    </div>
                    <Button onClick={() => setRunOpen(true)}>
                        <PlusIcon className="size-4" />
                        Buat periode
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
                            <CardTitle>Periode</CardTitle>
                            <CardDescription>{runs.length} run payroll</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-2">
                            {runs.length === 0 ? (
                                <p className="text-sm text-gray-500">Belum ada periode payroll.</p>
                            ) : (
                                runs.map((item) => (
                                    <button
                                        key={item.id}
                                        type="button"
                                        onClick={() =>
                                            router.get(
                                                '/school/payroll',
                                                { run_id: item.id },
                                                { preserveState: true, replace: true },
                                            )
                                        }
                                        className={`w-full rounded-lg border p-3 text-left transition-colors ${
                                            item.id === run?.id
                                                ? 'border-brand-300 bg-brand-50'
                                                : 'border-gray-100 hover:bg-gray-50'
                                        }`}
                                    >
                                        <div className="flex items-start justify-between gap-2">
                                            <p className="text-sm font-medium text-gray-800">{item.period}</p>
                                            {statusBadge(item.status)}
                                        </div>
                                        <p className="mt-1 text-xs text-gray-500">
                                            {item.items} item · {rupiah(item.net)}
                                        </p>
                                    </button>
                                ))
                            )}
                        </CardContent>
                    </Card>

                    <div className="flex flex-col gap-4 xl:col-span-2">
                        {!run ? (
                            <Card>
                                <CardContent className="py-12 text-center text-sm text-gray-500">
                                    Pilih atau buat periode payroll.
                                </CardContent>
                            </Card>
                        ) : (
                            <>
                                <Card>
                                    <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                                        <div>
                                            <CardTitle className="flex items-center gap-2">
                                                {run.period}
                                                {statusBadge(run.status)}
                                            </CardTitle>
                                            <CardDescription>
                                                {run.items.length} pegawai pada periode ini
                                            </CardDescription>
                                        </div>
                                        <div className="flex flex-wrap gap-2">
                                            {run.status === 'draft' && (
                                                <>
                                                    <Button
                                                        size="sm"
                                                        variant="outline"
                                                        onClick={() => setItemOpen(true)}
                                                    >
                                                        <PlusIcon className="size-4" />
                                                        Tambah item
                                                    </Button>
                                                    <Button
                                                        size="sm"
                                                        onClick={() =>
                                                            router.post(
                                                                `/school/payroll/${run.id}/process`,
                                                                {},
                                                                { preserveScroll: true },
                                                            )
                                                        }
                                                    >
                                                        Proses
                                                    </Button>
                                                </>
                                            )}
                                            {run.status === 'processed' && (
                                                <Button
                                                    size="sm"
                                                    onClick={() =>
                                                        router.post(
                                                            `/school/payroll/${run.id}/pay`,
                                                            {},
                                                            { preserveScroll: true },
                                                        )
                                                    }
                                                >
                                                    Bayar
                                                </Button>
                                            )}
                                        </div>
                                    </CardHeader>
                                    <CardContent className="grid gap-3 sm:grid-cols-4">
                                        {[
                                            { label: 'Bruto', value: run.totals.base },
                                            { label: 'Tunjangan', value: run.totals.allowances },
                                            { label: 'Potongan', value: run.totals.deductions },
                                            { label: 'Net', value: run.totals.net },
                                        ].map((card) => (
                                            <div key={card.label} className="rounded-lg bg-gray-50 p-3">
                                                <p className="text-xs text-gray-500">{card.label}</p>
                                                <p className="mt-1 text-sm font-semibold text-gray-800">
                                                    {rupiah(card.value)}
                                                </p>
                                            </div>
                                        ))}
                                    </CardContent>
                                </Card>

                                <Card>
                                    <CardHeader>
                                        <CardTitle>Item payroll</CardTitle>
                                    </CardHeader>
                                    <CardContent>
                                        <div className="overflow-x-auto">
                                            <Table>
                                                <TableHeader>
                                                    <TableRow className="border-b border-gray-100">
                                                        {[
                                                            'Pegawai',
                                                            'Tipe',
                                                            'Pokok',
                                                            'Tunjangan',
                                                            'Potongan',
                                                            'Net',
                                                        ].map((label) => (
                                                            <TableCell
                                                                key={label}
                                                                isHeader
                                                                className="py-3 text-left text-xs font-medium uppercase text-gray-500"
                                                            >
                                                                {label}
                                                            </TableCell>
                                                        ))}
                                                    </TableRow>
                                                </TableHeader>
                                                <TableBody>
                                                    {run.items.length === 0 ? (
                                                        <TableRow>
                                                            <TableCell
                                                                className="py-8 text-center text-sm text-gray-500"
                                                                colSpan={6}
                                                            >
                                                                Belum ada item. Tambahkan guru atau staff.
                                                            </TableCell>
                                                        </TableRow>
                                                    ) : (
                                                        run.items.map((item) => (
                                                            <TableRow
                                                                key={item.id}
                                                                className="border-b border-gray-50 last:border-0"
                                                            >
                                                                <TableCell className="py-3 text-sm font-medium text-gray-800">
                                                                    {item.employee || '-'}
                                                                </TableCell>
                                                                <TableCell className="py-3 text-sm capitalize text-gray-600">
                                                                    {item.type}
                                                                </TableCell>
                                                                <TableCell className="py-3 text-sm text-gray-600">
                                                                    {rupiah(item.base)}
                                                                </TableCell>
                                                                <TableCell className="py-3 text-sm text-gray-600">
                                                                    {rupiah(item.allowances)}
                                                                </TableCell>
                                                                <TableCell className="py-3 text-sm text-gray-600">
                                                                    {rupiah(item.deductions)}
                                                                </TableCell>
                                                                <TableCell className="py-3 text-sm font-semibold text-gray-800">
                                                                    {rupiah(item.net)}
                                                                </TableCell>
                                                            </TableRow>
                                                        ))
                                                    )}
                                                </TableBody>
                                            </Table>
                                        </div>
                                    </CardContent>
                                </Card>
                            </>
                        )}
                    </div>
                </div>
            </div>

            <PayrollRunDialog open={runOpen} onOpenChange={setRunOpen} />
            {run && (
                <PayrollItemDialog
                    open={itemOpen}
                    onOpenChange={setItemOpen}
                    runId={run.id}
                    teachers={teachers}
                    staff={staff}
                />
            )}
        </SchoolAdminLayout>
    );
}
