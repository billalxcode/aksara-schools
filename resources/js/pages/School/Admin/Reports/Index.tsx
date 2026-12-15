import { Head, router, usePage } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { ReportResult, ReportSummary } from '@/types/school';

interface ReportsIndexProps extends SharedProps {
    reports: ReportSummary[];
    filters: { report: string; from: string; to: string };
    result?: ReportResult | null;
}

const selectClass =
    'h-10 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20 sm:w-auto';

export default function ReportsIndex() {
    const { props } = usePage<ReportsIndexProps>();
    const { reports, filters, result } = props;
    const selected = reports.find((report) => report.key === filters.report);

    const run = (overrides: { report?: string; from?: string; to?: string } = {}) =>
        router.get(
            '/school/reports',
            {
                report: overrides.report ?? filters.report,
                from: overrides.from ?? filters.from,
                to: overrides.to ?? filters.to,
            },
            { preserveState: true, replace: true },
        );

    const exportHref = `/school/reports/export?report=${encodeURIComponent(filters.report)}&from=${encodeURIComponent(filters.from)}&to=${encodeURIComponent(filters.to)}`;

    return (
        <SchoolAdminLayout>
            <Head title="Laporan" />

            <div className="flex flex-col gap-6">
                <div>
                    <h2 className="text-2xl font-semibold text-gray-800">Laporan</h2>
                    <p className="mt-1 text-sm text-gray-500">
                        Jalankan report terdaftar dan unduh hasilnya sebagai CSV.
                    </p>
                </div>

                <Card>
                    <CardHeader>
                        <CardTitle>Filter</CardTitle>
                        <CardDescription>
                            {selected?.description ?? 'Pilih report untuk melihat deskripsinya.'}
                        </CardDescription>
                    </CardHeader>
                    <CardContent>
                        <form
                            className="flex flex-col gap-2 sm:flex-row sm:items-end"
                            onSubmit={(event) => {
                                event.preventDefault();
                                run();
                            }}
                        >
                            <select
                                className={selectClass}
                                value={filters.report}
                                onChange={(event) => run({ report: event.target.value })}
                                aria-label="Pilih report"
                            >
                                <option value="">Pilih report</option>
                                {reports.map((report) => (
                                    <option key={report.key} value={report.key}>
                                        {report.name}
                                    </option>
                                ))}
                            </select>
                            <div>
                                <label htmlFor="report-from" className="mb-1 block text-xs text-gray-500">
                                    Dari
                                </label>
                                <Input
                                    id="report-from"
                                    type="date"
                                    value={filters.from}
                                    onChange={(event) => run({ from: event.target.value })}
                                />
                            </div>
                            <div>
                                <label htmlFor="report-to" className="mb-1 block text-xs text-gray-500">
                                    Sampai
                                </label>
                                <Input
                                    id="report-to"
                                    type="date"
                                    value={filters.to}
                                    onChange={(event) => run({ to: event.target.value })}
                                />
                            </div>
                            <Button type="submit" variant="outline">
                                Jalankan
                            </Button>
                            {filters.report !== '' && (
                                <Button type="button" onClick={() => (window.location.href = exportHref)}>
                                    Ekspor CSV
                                </Button>
                            )}
                        </form>
                    </CardContent>
                </Card>

                <Card>
                    <CardHeader>
                        <CardTitle>Hasil</CardTitle>
                        <CardDescription>
                            {result ? `${result.rows.length} baris` : 'Belum ada report dijalankan.'}
                        </CardDescription>
                    </CardHeader>
                    <CardContent>
                        {!result ? (
                            <p className="py-10 text-center text-sm text-gray-500">Pilih report lalu tekan Jalankan.</p>
                        ) : (
                            <div className="overflow-x-auto">
                                <Table>
                                    <TableHeader>
                                        <TableRow className="border-b border-gray-100">
                                            {result.columns.map((column) => (
                                                <TableCell
                                                    key={column.key}
                                                    isHeader
                                                    className="py-3 text-left text-xs font-medium uppercase text-gray-500"
                                                >
                                                    {column.label}
                                                </TableCell>
                                            ))}
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {result.rows.length === 0 ? (
                                            <TableRow>
                                                <TableCell
                                                    className="py-8 text-center text-sm text-gray-500"
                                                    colSpan={Math.max(result.columns.length, 1)}
                                                >
                                                    Tidak ada data pada rentang ini.
                                                </TableCell>
                                            </TableRow>
                                        ) : (
                                            result.rows.map((row, rowIndex) => (
                                                <TableRow
                                                    key={rowIndex}
                                                    className="border-b border-gray-50 last:border-0"
                                                >
                                                    {row.map((value, cellIndex) => (
                                                        <TableCell
                                                            key={cellIndex}
                                                            className="py-2 text-sm text-gray-700"
                                                        >
                                                            {value || '-'}
                                                        </TableCell>
                                                    ))}
                                                </TableRow>
                                            ))
                                        )}
                                    </TableBody>
                                </Table>
                            </div>
                        )}
                    </CardContent>
                </Card>
            </div>
        </SchoolAdminLayout>
    );
}
