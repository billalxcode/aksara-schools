import { Head, router, usePage } from '@inertiajs/react';

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { CheckCircleIcon, TaskIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { PersonOption, TranscriptHistoryRow, TranscriptView } from '@/types/school';

interface TranscriptsIndexProps extends SharedProps {
    students: (PersonOption & { nis: string })[];
    years: { id: number; label: string; status: string }[];
    transcript?: TranscriptView | null;
    history: TranscriptHistoryRow[];
    filters: { studentId: number; academicYearId: number };
}

const selectClass =
    'h-10 rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

const statusBadge = (status: string) =>
    status === 'published' ? (
        <Badge color="success" variant="light" size="sm">
            Terbit
        </Badge>
    ) : (
        <Badge color="warning" variant="light" size="sm">
            Draft
        </Badge>
    );

export default function TranscriptsIndex() {
    const { props } = usePage<TranscriptsIndexProps>();
    const { students, years, transcript, history, filters } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;
    const error = typeof props.error === 'string' ? props.error : null;

    const visit = (overrides: { student_id?: string; academic_year_id?: string } = {}) => {
        router.get(
            '/school/transcripts',
            {
                student_id: overrides.student_id ?? String(filters.studentId ?? ''),
                academic_year_id: overrides.academic_year_id ?? String(filters.academicYearId ?? ''),
            },
            { preserveState: true, replace: true },
        );
    };

    const generate = () =>
        router.post(
            '/school/transcripts/generate',
            { student_id: filters.studentId, academic_year_id: filters.academicYearId },
            { preserveScroll: true },
        );

    return (
        <SchoolAdminLayout>
            <Head title="Akademik" />

            <div className="flex flex-col gap-6">
                <div>
                    <h2 className="text-2xl font-semibold text-gray-800">Transkrip</h2>
                    <p className="mt-1 text-sm text-gray-500">Rekap nilai seluruh semester dalam satu tahun ajaran.</p>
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

                <div className="flex flex-col gap-2 sm:flex-row">
                    <select
                        className={selectClass}
                        value={filters.studentId}
                        onChange={(event) => visit({ student_id: event.target.value })}
                        aria-label="Pilih siswa"
                    >
                        {students.map((student) => (
                            <option key={student.id} value={student.id}>
                                {student.name} ({student.nis})
                            </option>
                        ))}
                    </select>
                    <select
                        className={selectClass}
                        value={filters.academicYearId}
                        onChange={(event) => visit({ academic_year_id: event.target.value })}
                        aria-label="Pilih tahun ajaran"
                    >
                        {years.map((year) => (
                            <option key={year.id} value={year.id}>
                                {year.label}
                            </option>
                        ))}
                    </select>
                </div>

                <div className="grid gap-4 xl:grid-cols-3">
                    <Card className="xl:col-span-2">
                        <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                            <div>
                                <CardTitle>Transkrip tahun terpilih</CardTitle>
                                <CardDescription>
                                    {transcript
                                        ? `Rata-rata ${transcript.average} · ${transcript.lines.length} mapel`
                                        : 'Belum dibuat'}
                                </CardDescription>
                            </div>
                            <div className="flex flex-wrap gap-2">
                                {transcript ? (
                                    <>
                                        {transcript.status === 'draft' && (
                                            <>
                                                <Button variant="outline" size="sm" onClick={generate}>
                                                    Generate ulang
                                                </Button>
                                                <Button
                                                    size="sm"
                                                    onClick={() =>
                                                        router.post(
                                                            `/school/transcripts/${transcript.id}/publish`,
                                                            {},
                                                            { preserveScroll: true },
                                                        )
                                                    }
                                                >
                                                    Publikasikan
                                                </Button>
                                            </>
                                        )}
                                        {statusBadge(transcript.status)}
                                    </>
                                ) : (
                                    <Button
                                        size="sm"
                                        onClick={generate}
                                        disabled={filters.studentId === 0 || filters.academicYearId === 0}
                                    >
                                        <TaskIcon className="size-4" />
                                        Generate
                                    </Button>
                                )}
                            </div>
                        </CardHeader>
                        <CardContent>
                            {!transcript ? (
                                <p className="py-8 text-center text-sm text-gray-500">
                                    Belum ada transkrip untuk siswa dan tahun ini. Pastikan siswa punya enrollment dan
                                    nilai pada tahun tersebut.
                                </p>
                            ) : (
                                <div className="overflow-x-auto">
                                    <Table>
                                        <TableHeader>
                                            <TableRow className="border-b border-gray-100">
                                                {['Mapel', 'Nilai', 'Huruf', 'Narasi'].map((label) => (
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
                                            {transcript.lines.length === 0 ? (
                                                <TableRow>
                                                    <TableCell
                                                        className="py-8 text-center text-sm text-gray-500"
                                                        colSpan={4}
                                                    >
                                                        Tidak ada nilai pada tahun ini.
                                                    </TableCell>
                                                </TableRow>
                                            ) : (
                                                transcript.lines.map((line) => (
                                                    <TableRow
                                                        key={line.id}
                                                        className="border-b border-gray-50 last:border-0"
                                                    >
                                                        <TableCell className="py-3 text-sm font-medium text-gray-800">
                                                            {line.subject}
                                                        </TableCell>
                                                        <TableCell className="py-3 text-sm text-gray-600">
                                                            {line.numericScore ?? '-'}
                                                        </TableCell>
                                                        <TableCell className="py-3 text-sm text-gray-600">
                                                            {line.letterGrade ?? '-'}
                                                        </TableCell>
                                                        <TableCell className="max-w-md py-3 text-sm text-gray-600">
                                                            {line.narrative ?? '-'}
                                                        </TableCell>
                                                    </TableRow>
                                                ))
                                            )}
                                        </TableBody>
                                    </Table>
                                </div>
                            )}
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Riwayat transkrip</CardTitle>
                            <CardDescription>Semua tahun untuk siswa terpilih</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-2">
                            {history.length === 0 ? (
                                <p className="text-sm text-gray-500">Belum ada transkrip.</p>
                            ) : (
                                history.map((row) => (
                                    <div
                                        key={row.id}
                                        className="flex items-center justify-between gap-2 rounded-lg border border-gray-100 p-3"
                                    >
                                        <div>
                                            <p className="text-sm font-medium text-gray-800">
                                                {row.year || `#${row.id}`}
                                            </p>
                                            <p className="text-xs text-gray-500">
                                                {row.issuedAt
                                                    ? new Date(row.issuedAt).toLocaleDateString('id-ID')
                                                    : 'Belum diterbitkan'}
                                            </p>
                                        </div>
                                        {statusBadge(row.status)}
                                    </div>
                                ))
                            )}
                        </CardContent>
                    </Card>
                </div>
            </div>
        </SchoolAdminLayout>
    );
}
