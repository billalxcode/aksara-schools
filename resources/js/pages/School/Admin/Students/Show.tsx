import { Head, Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { StudentFormDialog } from '@/components/school/student-form-dialog';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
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
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { ArchiveIcon, ArrowLeftIcon, CalendarIcon, CheckCircleIcon, PencilIcon, UserCircleIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { ClassOption, EnrollmentRow, StudentGuardianRow, StudentRow } from '@/types/school';

interface StudentShowProps extends SharedProps {
    student: StudentRow;
    guardians: StudentGuardianRow[];
    enrollments: EnrollmentRow[];
    classes: ClassOption[];
}

const relationshipLabel = (relationship: string) =>
    ({
        father: 'Ayah',
        mother: 'Ibu',
        guardian: 'Wali',
        grandparent: 'Kakek/Nenek',
        sibling: 'Saudara',
        relative: 'Kerabat',
        foster: 'Asuh',
        other: 'Lainnya',
    })[relationship] ?? relationship;

const initials = (name: string) =>
    name
        .split(' ')
        .map((part) => part[0])
        .slice(0, 2)
        .join('')
        .toUpperCase();

const dateLabel = (value?: string | null) =>
    value ? new Intl.DateTimeFormat('id-ID', { dateStyle: 'long' }).format(new Date(value)) : '-';

export default function StudentShow() {
    const { props } = usePage<StudentShowProps>();
    const { student, guardians, enrollments, classes } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;
    const error = typeof props.error === 'string' ? props.error : null;

    const [editOpen, setEditOpen] = useState(false);
    const [archiveOpen, setArchiveOpen] = useState(false);

    return (
        <SchoolAdminLayout>
            <Head title={student.name} />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
                    <div className="flex items-center gap-3">
                        <Button
                            variant="outline"
                            size="icon"
                            onClick={() => router.visit('/school/students')}
                            aria-label="Kembali"
                        >
                            <ArrowLeftIcon className="size-4" />
                        </Button>
                        <div>
                            <h2 className="text-2xl font-semibold text-gray-800">{student.name}</h2>
                            <p className="mt-1 text-sm text-gray-500">NIS {student.nis}</p>
                        </div>
                    </div>
                    <div className="flex flex-wrap gap-2">
                        <Button variant="outline" onClick={() => setEditOpen(true)}>
                            <PencilIcon className="size-4" />
                            Edit
                        </Button>
                        <Button
                            variant="outline"
                            onClick={() => setArchiveOpen(true)}
                            disabled={student.status === 'archived'}
                        >
                            <ArchiveIcon className="size-4" />
                            Arsipkan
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

                <div className="grid gap-4 xl:grid-cols-3">
                    <Card className="xl:col-span-2">
                        <CardHeader>
                            <CardTitle>Profil siswa</CardTitle>
                            <CardDescription>Identitas utama dan status keanggotaan</CardDescription>
                        </CardHeader>
                        <CardContent className="flex flex-col gap-6 sm:flex-row sm:items-start">
                            <Avatar className="size-16">
                                <AvatarFallback className="text-lg">{initials(student.name)}</AvatarFallback>
                            </Avatar>
                            <dl className="grid flex-1 gap-4 sm:grid-cols-2">
                                <div>
                                    <dt className="text-xs uppercase text-gray-400">Nama lengkap</dt>
                                    <dd className="mt-1 text-sm font-medium text-gray-800">{student.name}</dd>
                                </div>
                                <div>
                                    <dt className="text-xs uppercase text-gray-400">Status</dt>
                                    <dd className="mt-1">
                                        {student.status === 'active' ? (
                                            <Badge color="success" variant="light" size="sm">
                                                Aktif
                                            </Badge>
                                        ) : (
                                            <Badge color="gray" variant="light" size="sm">
                                                {student.status}
                                            </Badge>
                                        )}
                                    </dd>
                                </div>
                                <div>
                                    <dt className="text-xs uppercase text-gray-400">NIS</dt>
                                    <dd className="mt-1 text-sm text-gray-700">{student.nis}</dd>
                                </div>
                                <div>
                                    <dt className="text-xs uppercase text-gray-400">NISN</dt>
                                    <dd className="mt-1 text-sm text-gray-700">{student.nisn ?? '-'}</dd>
                                </div>
                                <div>
                                    <dt className="text-xs uppercase text-gray-400">Jenis kelamin</dt>
                                    <dd className="mt-1 text-sm text-gray-700">
                                        {student.gender === 'female' ? 'Perempuan' : 'Laki-laki'}
                                    </dd>
                                </div>
                                <div>
                                    <dt className="text-xs uppercase text-gray-400">Tanggal lahir</dt>
                                    <dd className="mt-1 text-sm text-gray-700">{dateLabel(student.date_of_birth)}</dd>
                                </div>
                            </dl>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Kelas saat ini</CardTitle>
                            <CardDescription>Penempatan aktif</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <div className="flex items-center gap-3 rounded-lg border border-gray-100 p-4">
                                <span className="flex size-10 items-center justify-center rounded-lg bg-brand-50 text-brand-500">
                                    <CalendarIcon className="size-5" />
                                </span>
                                <div>
                                    <p className="text-sm font-medium text-gray-800">
                                        {student.class?.display_name ?? 'Belum ditempatkan'}
                                    </p>
                                    <p className="text-xs text-gray-500">
                                        {student.class ? 'Kelas aktif' : 'Hubungkan siswa ke kelas'}
                                    </p>
                                </div>
                            </div>
                        </CardContent>
                    </Card>
                </div>

                <div className="grid gap-4 xl:grid-cols-2">
                    <Card>
                        <CardHeader>
                            <CardTitle>Wali terhubung</CardTitle>
                            <CardDescription>{guardians.length} wali</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-3">
                            {guardians.length === 0 ? (
                                <p className="text-sm text-gray-500">Belum ada wali terhubung.</p>
                            ) : (
                                guardians.map((link) => (
                                    <div
                                        key={link.id}
                                        className="flex items-start justify-between gap-3 rounded-lg border border-gray-100 p-3"
                                    >
                                        <div className="flex items-start gap-3">
                                            <span className="flex size-9 items-center justify-center rounded-full bg-gray-50 text-gray-500">
                                                <UserCircleIcon className="size-5" />
                                            </span>
                                            <div>
                                                <p className="text-sm font-medium text-gray-800">
                                                    {link.guardian?.name ?? 'Wali'}
                                                </p>
                                                <p className="text-xs text-gray-500">
                                                    {relationshipLabel(link.guardian?.relationship ?? 'other')} ·{' '}
                                                    {link.guardian?.phone ?? link.guardian?.email ?? 'tanpa kontak'}
                                                </p>
                                            </div>
                                        </div>
                                        <div className="flex flex-wrap justify-end gap-1">
                                            {link.is_primary && (
                                                <Badge color="success" variant="light" size="sm">
                                                    Utama
                                                </Badge>
                                            )}
                                            {link.is_emergency && (
                                                <Badge color="warning" variant="light" size="sm">
                                                    Darurat
                                                </Badge>
                                            )}
                                            {link.receives_billing && (
                                                <Badge color="info" variant="light" size="sm">
                                                    Tagihan
                                                </Badge>
                                            )}
                                            {link.can_pickup && (
                                                <Badge color="gray" variant="light" size="sm">
                                                    Jemput
                                                </Badge>
                                            )}
                                        </div>
                                    </div>
                                ))
                            )}
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Riwayat enrollment</CardTitle>
                            <CardDescription>Perpindahan kelas siswa</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <div className="overflow-x-auto">
                                <Table>
                                    <TableHeader>
                                        <TableRow className="border-b border-gray-100">
                                            <TableCell
                                                isHeader
                                                className="py-2 text-left text-xs uppercase text-gray-500"
                                            >
                                                Kelas
                                            </TableCell>
                                            <TableCell
                                                isHeader
                                                className="py-2 text-left text-xs uppercase text-gray-500"
                                            >
                                                Mulai
                                            </TableCell>
                                            <TableCell
                                                isHeader
                                                className="py-2 text-left text-xs uppercase text-gray-500"
                                            >
                                                Selesai
                                            </TableCell>
                                            <TableCell
                                                isHeader
                                                className="py-2 text-left text-xs uppercase text-gray-500"
                                            >
                                                Status
                                            </TableCell>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {enrollments.length === 0 ? (
                                            <TableRow>
                                                <TableCell
                                                    className="py-6 text-center text-sm text-gray-500"
                                                    colSpan={4}
                                                >
                                                    Belum ada riwayat enrollment.
                                                </TableCell>
                                            </TableRow>
                                        ) : (
                                            enrollments.map((enrollment) => (
                                                <TableRow
                                                    key={enrollment.id}
                                                    className="border-b border-gray-50 last:border-0"
                                                >
                                                    <TableCell className="py-2 text-sm text-gray-700">
                                                        {enrollment.class?.display_name ?? '-'}
                                                    </TableCell>
                                                    <TableCell className="py-2 text-sm text-gray-600">
                                                        {dateLabel(enrollment.started_on)}
                                                    </TableCell>
                                                    <TableCell className="py-2 text-sm text-gray-600">
                                                        {dateLabel(enrollment.ended_on)}
                                                    </TableCell>
                                                    <TableCell className="py-2 text-sm text-gray-600">
                                                        {enrollment.status}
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
            </div>

            <StudentFormDialog open={editOpen} onOpenChange={setEditOpen} classes={classes} student={student} />

            <Dialog open={archiveOpen} onOpenChange={setArchiveOpen}>
                <DialogContent className="max-w-md">
                    <DialogHeader>
                        <DialogTitle>Arsipkan siswa?</DialogTitle>
                        <DialogDescription>
                            {student.name} akan berstatus arsip. Data historis tetap tersimpan dan tidak dihapus.
                        </DialogDescription>
                    </DialogHeader>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setArchiveOpen(false)}>
                            Batal
                        </Button>
                        <Button
                            variant="destructive"
                            onClick={() =>
                                router.post(
                                    `/school/students/${student.id}/archive`,
                                    {},
                                    {
                                        preserveScroll: true,
                                        onSuccess: () => setArchiveOpen(false),
                                    },
                                )
                            }
                        >
                            Arsipkan
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </SchoolAdminLayout>
    );
}
