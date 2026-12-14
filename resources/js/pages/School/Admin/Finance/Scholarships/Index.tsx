import { Head, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import {
    EndAwardDialog,
    ScholarshipAwardDialog,
    ScholarshipProgramDialog,
} from '@/components/school/scholarship-dialogs';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { CheckCircleIcon, PlusIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { ScholarshipAwardRow, ScholarshipProgramRow, StudentOption } from '@/types/school';
import { rupiah } from '@/utils/finance';

interface ScholarshipsIndexProps extends SharedProps {
    programs: ScholarshipProgramRow[];
    awards: ScholarshipAwardRow[];
    students: StudentOption[];
    years: { id: number; label: string }[];
    types: string[];
    statuses: string[];
    filters: { programId: number; status: string };
    pagination: { page: number; perPage: number; total: number; lastPage: number };
    stats: { programs: number; activeAwards: number; endedAwards: number; students: number };
}

const selectClass =
    'h-10 rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

const typeLabel = (value: string) =>
    ({ scholarship: 'Beasiswa', discount: 'Diskon', waiver: 'Keringanan' })[value] ?? value;
const statusLabel = (value: string) => ({ active: 'Aktif', ended: 'Selesai', revoked: 'Dicabut' })[value] ?? value;

const statusBadge = (status: string) => (
    <Badge color={status === 'active' ? 'success' : status === 'revoked' ? 'error' : 'gray'} variant="light" size="sm">
        {statusLabel(status)}
    </Badge>
);

export default function ScholarshipsIndex() {
    const { props } = usePage<ScholarshipsIndexProps>();
    const { programs, awards, students, years, types, statuses, filters, pagination, stats } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;
    const error = typeof props.error === 'string' ? props.error : null;

    const [programOpen, setProgramOpen] = useState(false);
    const [awardOpen, setAwardOpen] = useState(false);
    const [ending, setEnding] = useState<ScholarshipAwardRow | null>(null);

    const visit = (page: number, overrides: { program_id?: string; status?: string } = {}) =>
        router.get(
            '/school/scholarships',
            {
                program_id: overrides.program_id ?? String(filters.programId ?? ''),
                status: overrides.status ?? filters.status,
                page,
            },
            { preserveState: true, replace: true },
        );

    const statCards = [
        { label: 'Program', value: stats.programs },
        { label: 'Beasiswa aktif', value: stats.activeAwards },
        { label: 'Selesai/dicabut', value: stats.endedAwards },
        { label: 'Siswa penerima', value: stats.students },
    ];

    return (
        <SchoolAdminLayout>
            <Head title="Keuangan" />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
                    <div>
                        <h2 className="text-2xl font-semibold text-gray-800">Beasiswa & Diskon</h2>
                        <p className="mt-1 text-sm text-gray-500">Program potongan biaya dan penerimanya.</p>
                    </div>
                    <div className="flex flex-wrap gap-2">
                        <Button variant="outline" onClick={() => setProgramOpen(true)}>
                            <PlusIcon className="size-4" />
                            Buat program
                        </Button>
                        <Button
                            onClick={() => setAwardOpen(true)}
                            disabled={programs.length === 0 || students.length === 0}
                        >
                            <PlusIcon className="size-4" />
                            Beri beasiswa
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

                <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
                    {programs.length === 0 ? (
                        <Card className="sm:col-span-2 xl:col-span-3">
                            <CardContent className="py-10 text-center text-sm text-gray-500">
                                Belum ada program beasiswa. Buat program terlebih dahulu.
                            </CardContent>
                        </Card>
                    ) : (
                        programs.map((program) => (
                            <Card key={program.id}>
                                <CardHeader className="gap-2">
                                    <div className="flex items-start justify-between gap-2">
                                        <CardTitle className="text-base">{program.name}</CardTitle>
                                        <Badge
                                            color={
                                                program.type === 'scholarship'
                                                    ? 'primary'
                                                    : program.type === 'discount'
                                                      ? 'info'
                                                      : 'warning'
                                            }
                                            variant="light"
                                            size="sm"
                                        >
                                            {typeLabel(program.type)}
                                        </Badge>
                                    </div>
                                    <CardDescription>
                                        {program.percentage
                                            ? `${program.percentage}%`
                                            : program.amount
                                              ? rupiah(program.amount)
                                              : '-'}{' '}
                                        · kode {program.code}
                                    </CardDescription>
                                </CardHeader>
                                <CardContent className="flex items-center justify-between text-sm text-gray-600">
                                    <span>{program.activeAwards} penerima aktif</span>
                                    <span className="text-xs text-gray-400">{program.totalAwards} total</span>
                                </CardContent>
                            </Card>
                        ))
                    )}
                </div>

                <Card>
                    <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                        <div>
                            <CardTitle>Penerima</CardTitle>
                            <CardDescription>{pagination.total} pemberian</CardDescription>
                        </div>
                        <div className="flex flex-col gap-2 sm:flex-row">
                            <select
                                className={selectClass}
                                value={filters.programId}
                                onChange={(event) => visit(1, { program_id: event.target.value })}
                                aria-label="Filter program"
                            >
                                <option value={0}>Semua program</option>
                                {programs.map((program) => (
                                    <option key={program.id} value={program.id}>
                                        {program.name}
                                    </option>
                                ))}
                            </select>
                            <select
                                className={selectClass}
                                value={filters.status}
                                onChange={(event) => visit(1, { status: event.target.value })}
                                aria-label="Filter status"
                            >
                                <option value="">Semua status</option>
                                {statuses.map((status) => (
                                    <option key={status} value={status}>
                                        {statusLabel(status)}
                                    </option>
                                ))}
                            </select>
                        </div>
                    </CardHeader>
                    <CardContent>
                        <div className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow className="border-b border-gray-100">
                                        {['Siswa', 'Program', 'Tahun', 'Diberikan', 'Berakhir', 'Status', ''].map(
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
                                    {awards.length === 0 ? (
                                        <TableRow>
                                            <TableCell className="py-10 text-center text-sm text-gray-500" colSpan={7}>
                                                Belum ada pemberian beasiswa.
                                            </TableCell>
                                        </TableRow>
                                    ) : (
                                        awards.map((award) => (
                                            <TableRow key={award.id} className="border-b border-gray-50 last:border-0">
                                                <TableCell className="py-3 text-sm font-medium text-gray-800">
                                                    {award.student ?? '-'}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {award.program ?? '-'}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {award.year ?? '-'}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {award.awardedOn}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {award.endedOn ?? '-'}
                                                </TableCell>
                                                <TableCell className="py-3">{statusBadge(award.status)}</TableCell>
                                                <TableCell className="py-3">
                                                    {award.status === 'active' && (
                                                        <Button
                                                            size="sm"
                                                            variant="outline"
                                                            onClick={() => setEnding(award)}
                                                        >
                                                            Tutup
                                                        </Button>
                                                    )}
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

            <ScholarshipProgramDialog open={programOpen} onOpenChange={setProgramOpen} types={types} />
            <ScholarshipAwardDialog
                open={awardOpen}
                onOpenChange={setAwardOpen}
                programs={programs}
                students={students}
                years={years}
            />
            <EndAwardDialog open={ending !== null} onOpenChange={(open) => !open && setEnding(null)} award={ending} />
        </SchoolAdminLayout>
    );
}
