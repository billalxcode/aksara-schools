import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { StudentFormDialog } from '@/components/school/student-form-dialog';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { ArchiveIcon, CheckCircleIcon, PlusIcon, UserCircleIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { ClassOption, StudentRow } from '@/types/school';

interface StudentsIndexProps extends SharedProps {
    students: StudentRow[];
    classes: ClassOption[];
    filters: { search: string; status: string; classId: number };
    pagination: { page: number; perPage: number; total: number; lastPage: number };
    stats: { active: number; archived: number; newThisMonth: number };
    distribution: { id: number; name: string; students: number; capacity: number }[];
}

const selectClass =
    'h-10 rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

const genderLabel = (gender: string) => (gender === 'female' ? 'Perempuan' : 'Laki-laki');

function statusBadge(status: string) {
    switch (status) {
        case 'active':
            return (
                <Badge color="success" variant="light" size="sm">
                    Aktif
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
                <Badge color="warning" variant="light" size="sm">
                    {status}
                </Badge>
            );
    }
}

export default function StudentsIndex() {
    const { props } = usePage<StudentsIndexProps>();
    const { students, classes, filters, pagination, stats, distribution } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;
    const error = typeof props.error === 'string' ? props.error : null;

    const [search, setSearch] = useState(filters.search ?? '');
    const [status, setStatus] = useState(filters.status ?? '');
    const [classID, setClassID] = useState(filters.classId ? String(filters.classId) : '');
    const [dialogOpen, setDialogOpen] = useState(false);

    useEffect(() => {
        setSearch(filters.search ?? '');
    }, [filters.search]);

    const visit = (page: number, overrides: { search?: string; status?: string; class_id?: string } = {}) => {
        router.get(
            '/school/students',
            {
                search: overrides.search ?? search,
                status: overrides.status ?? status,
                class_id: overrides.class_id ?? classID,
                page,
            },
            { preserveState: true, replace: true },
        );
    };

    const statCards = [
        { label: 'Siswa aktif', value: stats.active, icon: UserCircleIcon },
        { label: 'Baru bulan ini', value: stats.newThisMonth, icon: CheckCircleIcon },
        { label: 'Diarsipkan', value: stats.archived, icon: ArchiveIcon },
    ];

    return (
        <SchoolAdminLayout>
            <Head title="Siswa" />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
                    <div>
                        <h2 className="text-2xl font-semibold text-gray-800">Siswa</h2>
                        <p className="mt-1 text-sm text-gray-500">Kelola data siswa, kelas, dan status keanggotaan.</p>
                    </div>
                    <Button onClick={() => setDialogOpen(true)}>
                        <PlusIcon className="size-4" />
                        Tambah siswa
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

                <div className="grid gap-4 sm:grid-cols-3">
                    {statCards.map((card) => {
                        const Icon = card.icon;

                        return (
                            <Card key={card.label}>
                                <CardContent className="flex items-center justify-between gap-3 p-5">
                                    <div>
                                        <p className="text-sm text-gray-500">{card.label}</p>
                                        <p className="mt-1 text-2xl font-semibold text-gray-800">{card.value}</p>
                                    </div>
                                    <span className="flex size-10 items-center justify-center rounded-lg bg-brand-50 text-brand-500">
                                        <Icon className="size-5" />
                                    </span>
                                </CardContent>
                            </Card>
                        );
                    })}
                </div>

                <div className="grid gap-4 xl:grid-cols-3">
                    <Card className="xl:col-span-2">
                        <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                            <div>
                                <CardTitle>Daftar siswa</CardTitle>
                                <CardDescription>{pagination.total} siswa ditemukan</CardDescription>
                            </div>
                        </CardHeader>
                        <CardContent>
                            <form
                                className="mb-4 flex flex-col gap-2 sm:flex-row"
                                onSubmit={(event) => {
                                    event.preventDefault();
                                    visit(1);
                                }}
                            >
                                <Input
                                    placeholder="Cari nama atau NIS..."
                                    value={search}
                                    onChange={(event) => setSearch(event.target.value)}
                                    className="sm:flex-1"
                                />
                                <select
                                    className={selectClass}
                                    value={status}
                                    onChange={(event) => {
                                        setStatus(event.target.value);
                                        visit(1, { status: event.target.value });
                                    }}
                                    aria-label="Filter status"
                                >
                                    <option value="">Semua status</option>
                                    <option value="active">Aktif</option>
                                    <option value="inactive">Nonaktif</option>
                                    <option value="suspended">Suspensi</option>
                                    <option value="archived">Arsip</option>
                                </select>
                                <select
                                    className={selectClass}
                                    value={classID}
                                    onChange={(event) => {
                                        setClassID(event.target.value);
                                        visit(1, { class_id: event.target.value });
                                    }}
                                    aria-label="Filter kelas"
                                >
                                    <option value="">Semua kelas</option>
                                    {classes.map((option) => (
                                        <option key={option.id} value={option.id}>
                                            {option.name}
                                        </option>
                                    ))}
                                </select>
                                <Button type="submit" variant="outline">
                                    Cari
                                </Button>
                            </form>

                            <div className="overflow-x-auto">
                                <Table>
                                    <TableHeader>
                                        <TableRow className="border-b border-gray-100">
                                            <TableCell
                                                isHeader
                                                className="py-3 text-left text-xs font-medium uppercase text-gray-500"
                                            >
                                                NIS
                                            </TableCell>
                                            <TableCell
                                                isHeader
                                                className="py-3 text-left text-xs font-medium uppercase text-gray-500"
                                            >
                                                Nama
                                            </TableCell>
                                            <TableCell
                                                isHeader
                                                className="py-3 text-left text-xs font-medium uppercase text-gray-500"
                                            >
                                                Kelas
                                            </TableCell>
                                            <TableCell
                                                isHeader
                                                className="py-3 text-left text-xs font-medium uppercase text-gray-500"
                                            >
                                                Gender
                                            </TableCell>
                                            <TableCell
                                                isHeader
                                                className="py-3 text-left text-xs font-medium uppercase text-gray-500"
                                            >
                                                Status
                                            </TableCell>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {students.length === 0 ? (
                                            <TableRow>
                                                <TableCell
                                                    className="py-10 text-center text-sm text-gray-500"
                                                    colSpan={5}
                                                >
                                                    Belum ada siswa yang cocok. Tambahkan siswa baru atau ubah filter.
                                                </TableCell>
                                            </TableRow>
                                        ) : (
                                            students.map((student) => (
                                                <TableRow
                                                    key={student.id}
                                                    className="border-b border-gray-50 last:border-0"
                                                >
                                                    <TableCell className="py-3 text-sm text-gray-600">
                                                        {student.nis}
                                                    </TableCell>
                                                    <TableCell className="py-3">
                                                        <Link
                                                            href={`/school/students/${student.id}`}
                                                            className="text-sm font-medium text-brand-600 hover:underline"
                                                        >
                                                            {student.name}
                                                        </Link>
                                                    </TableCell>
                                                    <TableCell className="py-3 text-sm text-gray-600">
                                                        {student.class?.display_name ?? '-'}
                                                    </TableCell>
                                                    <TableCell className="py-3 text-sm text-gray-600">
                                                        {genderLabel(student.gender)}
                                                    </TableCell>
                                                    <TableCell className="py-3">
                                                        {statusBadge(student.status)}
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

                    <Card>
                        <CardHeader>
                            <CardTitle>Distribusi kelas</CardTitle>
                            <CardDescription>Jumlah siswa aktif per kelas</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-3">
                            {distribution.length === 0 ? (
                                <p className="text-sm text-gray-500">Belum ada kelas pada tahun ini.</p>
                            ) : (
                                distribution.map((row) => {
                                    const percent =
                                        row.capacity > 0 ? Math.min((row.students / row.capacity) * 100, 100) : 0;

                                    return (
                                        <div key={row.id}>
                                            <div className="mb-1 flex items-center justify-between text-sm">
                                                <span className="truncate text-gray-600">{row.name}</span>
                                                <span className="shrink-0 font-medium text-gray-800">
                                                    {row.students}/{row.capacity || '-'}
                                                </span>
                                            </div>
                                            <div className="h-2 overflow-hidden rounded-full bg-gray-100">
                                                <div
                                                    className="h-full rounded-full bg-brand-500"
                                                    style={{ width: `${percent}%` }}
                                                />
                                            </div>
                                        </div>
                                    );
                                })
                            )}
                        </CardContent>
                    </Card>
                </div>
            </div>

            <StudentFormDialog open={dialogOpen} onOpenChange={setDialogOpen} classes={classes} />
        </SchoolAdminLayout>
    );
}
