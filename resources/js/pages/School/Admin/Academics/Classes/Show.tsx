import { Head, Link, router, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { ArrowLeftIcon, CalendarIcon, ClockIcon, UserCircleIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { ClassDetail, ScheduleRow, StudentRow, SubjectSummary } from '@/types/school';

interface ClassShowProps extends SharedProps {
    class: ClassDetail;
    students: StudentRow[];
    schedule: ScheduleRow[];
    subjects: SubjectSummary[];
}

const dayNames = ['', 'Senin', 'Selasa', 'Rabu', 'Kamis', 'Jumat', 'Sabtu', 'Minggu'];

const timeLabel = (minutes?: number) => {
    if (minutes === undefined) {
        return '-';
    }

    return `${String(Math.floor(minutes / 60)).padStart(2, '0')}:${String(minutes % 60).padStart(2, '0')}`;
};

export default function ClassShow() {
    const { props } = usePage<ClassShowProps>();
    const { class: classRow, students, schedule, subjects } = props;
    const percent = classRow.capacity > 0 ? Math.min((classRow.studentCount / classRow.capacity) * 100, 100) : 0;

    const scheduleByDay = [1, 2, 3, 4, 5, 6, 7]
        .map((day) => ({ day, entries: schedule.filter((entry) => entry.dayOfWeek === day) }))
        .filter((group) => group.entries.length > 0);

    return (
        <SchoolAdminLayout>
            <Head title={classRow.displayName} />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
                    <div className="flex items-center gap-3">
                        <Button
                            variant="outline"
                            size="icon"
                            onClick={() => router.visit('/school/classes')}
                            aria-label="Kembali"
                        >
                            <ArrowLeftIcon className="size-4" />
                        </Button>
                        <div>
                            <h2 className="text-2xl font-semibold text-gray-800">{classRow.displayName}</h2>
                            <p className="mt-1 text-sm text-gray-500">
                                {classRow.year} · Kode {classRow.code}
                            </p>
                        </div>
                    </div>
                    <div className="flex flex-wrap gap-1">
                        <Badge color="primary" variant="light" size="sm">
                            {classRow.grade}
                        </Badge>
                        {classRow.track && (
                            <Badge color="info" variant="light" size="sm">
                                {classRow.track}
                            </Badge>
                        )}
                        <Badge color="gray" variant="light" size="sm">
                            Section {classRow.section}
                        </Badge>
                    </div>
                </div>

                <div className="grid gap-4 xl:grid-cols-3">
                    <Card>
                        <CardHeader>
                            <CardTitle>Informasi kelas</CardTitle>
                            <CardDescription>Ringkasan penempatan</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-4">
                            <dl className="grid grid-cols-2 gap-3 text-sm">
                                <div>
                                    <dt className="text-xs uppercase text-gray-400">Tahun ajaran</dt>
                                    <dd className="mt-1 font-medium text-gray-800">{classRow.year}</dd>
                                </div>
                                <div>
                                    <dt className="text-xs uppercase text-gray-400">Jenjang</dt>
                                    <dd className="mt-1 font-medium text-gray-800">{classRow.grade}</dd>
                                </div>
                                <div>
                                    <dt className="text-xs uppercase text-gray-400">Track</dt>
                                    <dd className="mt-1 font-medium text-gray-800">{classRow.track || '-'}</dd>
                                </div>
                                <div>
                                    <dt className="text-xs uppercase text-gray-400">Status</dt>
                                    <dd className="mt-1">
                                        <Badge color="success" variant="light" size="sm">
                                            {classRow.status}
                                        </Badge>
                                    </dd>
                                </div>
                            </dl>

                            <div>
                                <div className="mb-1 flex items-center justify-between text-sm">
                                    <span className="text-gray-500">Keterisian</span>
                                    <span className="font-medium text-gray-800">
                                        {classRow.studentCount}/{classRow.capacity}
                                    </span>
                                </div>
                                <div className="h-2 overflow-hidden rounded-full bg-gray-100">
                                    <div
                                        className="h-full rounded-full bg-brand-500"
                                        style={{ width: `${percent}%` }}
                                    />
                                </div>
                            </div>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Wali kelas</CardTitle>
                            <CardDescription>Guru penanggung jawab kelas</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {classRow.homeroom ? (
                                <div className="flex items-center gap-3 rounded-lg border border-gray-100 p-4">
                                    <span className="flex size-10 items-center justify-center rounded-full bg-gray-50 text-gray-500">
                                        <UserCircleIcon className="size-5" />
                                    </span>
                                    <p className="text-sm font-medium text-gray-800">{classRow.homeroom.name}</p>
                                </div>
                            ) : (
                                <div className="rounded-lg border border-dashed border-gray-200 p-4 text-center">
                                    <p className="text-sm font-medium text-gray-700">Belum ditugaskan</p>
                                    <p className="mt-1 text-xs text-gray-500">
                                        Penugasan wali kelas menunggu modul penugasan guru.
                                    </p>
                                    <Button className="mt-3" size="sm" variant="outline" disabled>
                                        Tetapkan wali
                                    </Button>
                                </div>
                            )}
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Mapel & guru</CardTitle>
                            <CardDescription>Dari jadwal yang tersusun</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-2">
                            {subjects.length === 0 ? (
                                <p className="text-sm text-gray-500">Belum ada mapel pada jadwal kelas ini.</p>
                            ) : (
                                subjects.map((subject) => (
                                    <div
                                        key={subject.id}
                                        className="flex items-center justify-between gap-2 rounded-lg border border-gray-100 p-3"
                                    >
                                        <div className="min-w-0">
                                            <p className="truncate text-sm font-medium text-gray-800">{subject.name}</p>
                                            <p className="truncate text-xs text-gray-500">
                                                {subject.teacher || 'Guru belum ditentukan'}
                                            </p>
                                        </div>
                                        <Badge color="gray" variant="light" size="sm">
                                            {subject.periods} jam
                                        </Badge>
                                    </div>
                                ))
                            )}
                        </CardContent>
                    </Card>
                </div>

                <Card>
                    <CardHeader>
                        <CardTitle>Daftar siswa</CardTitle>
                        <CardDescription>{students.length} siswa di kelas ini</CardDescription>
                    </CardHeader>
                    <CardContent>
                        <div className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow className="border-b border-gray-100">
                                        {['NIS', 'Nama', 'Gender', 'Status'].map((label) => (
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
                                    {students.length === 0 ? (
                                        <TableRow>
                                            <TableCell className="py-10 text-center text-sm text-gray-500" colSpan={4}>
                                                Belum ada siswa di kelas ini.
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
                                                    {student.gender === 'female' ? 'Perempuan' : 'Laki-laki'}
                                                </TableCell>
                                                <TableCell className="py-3">
                                                    <Badge
                                                        color={student.status === 'active' ? 'success' : 'gray'}
                                                        variant="light"
                                                        size="sm"
                                                    >
                                                        {student.status}
                                                    </Badge>
                                                </TableCell>
                                            </TableRow>
                                        ))
                                    )}
                                </TableBody>
                            </Table>
                        </div>
                    </CardContent>
                </Card>

                <Card>
                    <CardHeader>
                        <CardTitle>Jadwal kelas</CardTitle>
                        <CardDescription>Slot pelajaran per hari</CardDescription>
                    </CardHeader>
                    <CardContent className="space-y-4">
                        {scheduleByDay.length === 0 ? (
                            <p className="text-sm text-gray-500">Belum ada jadwal untuk kelas ini.</p>
                        ) : (
                            scheduleByDay.map((group) => (
                                <div key={group.day}>
                                    <div className="mb-2 flex items-center gap-2">
                                        <CalendarIcon className="size-4 text-gray-400" />
                                        <h4 className="text-sm font-semibold text-gray-700">{dayNames[group.day]}</h4>
                                    </div>
                                    <div className="space-y-2">
                                        {group.entries.map((entry) => (
                                            <div
                                                key={entry.id}
                                                className="flex items-start gap-3 rounded-lg border border-gray-100 p-3"
                                            >
                                                <span className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-gray-50 text-gray-500">
                                                    <ClockIcon className="size-4" />
                                                </span>
                                                <div className="min-w-0 flex-1">
                                                    <p className="truncate text-sm font-medium text-gray-800">
                                                        {entry.subject ?? 'Mata pelajaran'} · {entry.period ?? 'Period'}
                                                    </p>
                                                    <p className="text-xs text-gray-500">
                                                        {entry.teacher || 'Guru belum ditentukan'} ·{' '}
                                                        {timeLabel(entry.startsAtMinute)}–
                                                        {timeLabel(entry.endsAtMinute)}
                                                    </p>
                                                </div>
                                            </div>
                                        ))}
                                    </div>
                                </div>
                            ))
                        )}
                    </CardContent>
                </Card>
            </div>
        </SchoolAdminLayout>
    );
}
