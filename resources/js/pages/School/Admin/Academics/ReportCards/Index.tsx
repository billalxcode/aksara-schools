import { Head, Link, router, usePage } from '@inertiajs/react';

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { CheckCircleIcon, TaskIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { PersonOption, ReportCardRow, TermOption } from '@/types/school';

interface ReportCardsIndexProps extends SharedProps {
    classes: PersonOption[];
    terms: TermOption[];
    rows: ReportCardRow[];
    filters: { classId: number; termId: number };
    stats: { students: number; generated: number; published: number; missing: number };
}

const selectClass =
    'h-10 rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

const statusBadge = (status: string) => {
    switch (status) {
        case 'published':
            return (
                <Badge color="success" variant="light" size="sm">
                    Terbit
                </Badge>
            );
        case 'draft':
            return (
                <Badge color="warning" variant="light" size="sm">
                    Draft
                </Badge>
            );
        case 'archived':
            return (
                <Badge color="gray" variant="light" size="sm">
                    Arsip
                </Badge>
            );
        default:
            return (
                <Badge color="gray" variant="light" size="sm">
                    Belum dibuat
                </Badge>
            );
    }
};

export default function ReportCardsIndex() {
    const { props } = usePage<ReportCardsIndexProps>();
    const { classes, terms, rows, filters, stats } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;
    const error = typeof props.error === 'string' ? props.error : null;

    const visit = (overrides: { class_id?: string; term_id?: string } = {}) => {
        router.get(
            '/school/report-cards',
            {
                class_id: overrides.class_id ?? String(filters.classId ?? ''),
                term_id: overrides.term_id ?? String(filters.termId ?? ''),
            },
            { preserveState: true, replace: true },
        );
    };

    const canGenerate = filters.classId !== 0 && filters.termId !== 0;
    const statCards = [
        { label: 'Siswa', value: stats.students },
        { label: 'Rapor dibuat', value: stats.generated },
        { label: 'Terbit', value: stats.published },
        { label: 'Belum dibuat', value: stats.missing },
    ];

    return (
        <SchoolAdminLayout>
            <Head title="Akademik" />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
                    <div>
                        <h2 className="text-2xl font-semibold text-gray-800">Rapor</h2>
                        <p className="mt-1 text-sm text-gray-500">
                            Generate rapor dari nilai semester, lalu publikasikan.
                        </p>
                    </div>
                    <Button
                        disabled={!canGenerate}
                        onClick={() =>
                            router.post(
                                '/school/report-cards/generate-all',
                                { class_id: filters.classId, term_id: filters.termId },
                                { preserveScroll: true },
                            )
                        }
                    >
                        <TaskIcon className="size-4" />
                        Generate semua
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

                <div className="flex flex-col gap-2 sm:flex-row">
                    <select
                        className={selectClass}
                        value={filters.classId}
                        onChange={(event) => visit({ class_id: event.target.value })}
                        aria-label="Filter kelas"
                    >
                        {classes.map((option) => (
                            <option key={option.id} value={option.id}>
                                {option.name}
                            </option>
                        ))}
                    </select>
                    <select
                        className={selectClass}
                        value={filters.termId}
                        onChange={(event) => visit({ term_id: event.target.value })}
                        aria-label="Filter semester"
                    >
                        {terms.map((option) => (
                            <option key={option.id} value={option.id}>
                                {option.name} ({option.sequence})
                            </option>
                        ))}
                    </select>
                </div>

                <Card>
                    <CardHeader>
                        <CardTitle>Status rapor kelas</CardTitle>
                        <CardDescription>{rows.length} siswa aktif</CardDescription>
                    </CardHeader>
                    <CardContent>
                        <div className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow className="border-b border-gray-100">
                                        {['NIS', 'Nama', 'Status', 'Mapel', 'Rata-rata', 'Aksi'].map((label) => (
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
                                    {rows.length === 0 ? (
                                        <TableRow>
                                            <TableCell className="py-10 text-center text-sm text-gray-500" colSpan={6}>
                                                Belum ada siswa aktif pada kelas ini.
                                            </TableCell>
                                        </TableRow>
                                    ) : (
                                        rows.map((row) => (
                                            <TableRow
                                                key={row.studentId}
                                                className="border-b border-gray-50 last:border-0"
                                            >
                                                <TableCell className="py-3 text-sm text-gray-600">{row.nis}</TableCell>
                                                <TableCell className="py-3 text-sm font-medium text-gray-800">
                                                    {row.name}
                                                </TableCell>
                                                <TableCell className="py-3">{statusBadge(row.status)}</TableCell>
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {row.lines}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {row.average}
                                                </TableCell>
                                                <TableCell className="py-3">
                                                    <div className="flex flex-wrap gap-1">
                                                        {row.reportCardId ? (
                                                            <>
                                                                <Link
                                                                    href={`/school/report-cards/${row.reportCardId}`}
                                                                    className="inline-flex h-8 items-center rounded-lg border border-gray-300 px-3 text-xs font-medium text-gray-700 hover:bg-gray-50"
                                                                >
                                                                    Lihat
                                                                </Link>
                                                                {row.status === 'draft' && (
                                                                    <>
                                                                        <Button
                                                                            size="sm"
                                                                            variant="outline"
                                                                            onClick={() =>
                                                                                router.post(
                                                                                    '/school/report-cards/generate',
                                                                                    {
                                                                                        student_id: row.studentId,
                                                                                        term_id: filters.termId,
                                                                                    },
                                                                                    { preserveScroll: true },
                                                                                )
                                                                            }
                                                                        >
                                                                            Generate ulang
                                                                        </Button>
                                                                        <Button
                                                                            size="sm"
                                                                            onClick={() =>
                                                                                router.post(
                                                                                    `/school/report-cards/${row.reportCardId}/publish`,
                                                                                    {},
                                                                                    { preserveScroll: true },
                                                                                )
                                                                            }
                                                                        >
                                                                            Publikasikan
                                                                        </Button>
                                                                    </>
                                                                )}
                                                            </>
                                                        ) : (
                                                            <Button
                                                                size="sm"
                                                                variant="outline"
                                                                disabled={filters.termId === 0}
                                                                onClick={() =>
                                                                    router.post(
                                                                        '/school/report-cards/generate',
                                                                        {
                                                                            student_id: row.studentId,
                                                                            term_id: filters.termId,
                                                                        },
                                                                        { preserveScroll: true },
                                                                    )
                                                                }
                                                            >
                                                                Generate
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
                    </CardContent>
                </Card>
            </div>
        </SchoolAdminLayout>
    );
}
