import { Head, router, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { UsersIcon } from '@/icons';
import TeacherLayout from '@/layouts/teacher-layout';
import type { SharedProps } from '@/types/app';

interface TeacherClassesProps extends SharedProps {
    classes: { id: number; name: string; slots: number; subjects: number }[];
    selected?: {
        id: number;
        name: string;
        students: { id: number; name: string; nis: string; attendance?: string }[];
        subjects: string[];
        slots: {
            id: number;
            day: string;
            dayOfWeek: number;
            subject?: string;
            period?: string;
            startsAtMinute?: number;
            endsAtMinute?: number;
        }[];
        homeroom: boolean;
    } | null;
    filters: { classId: number };
    stats: { classes: number; slots: number; subjects: number };
}

const timeLabel = (minutes?: number) => {
    if (minutes === undefined) {
        return '-';
    }

    return `${String(Math.floor(minutes / 60)).padStart(2, '0')}:${String(minutes % 60).padStart(2, '0')}`;
};

const attendanceBadge = (status?: string) => {
    switch (status) {
        case 'present':
            return (
                <Badge color="success" variant="light" size="sm">
                    Hadir
                </Badge>
            );
        case 'absent':
            return (
                <Badge color="error" variant="light" size="sm">
                    Alfa
                </Badge>
            );
        case 'late':
            return (
                <Badge color="warning" variant="light" size="sm">
                    Terlambat
                </Badge>
            );
        case 'sick':
            return (
                <Badge color="info" variant="light" size="sm">
                    Sakit
                </Badge>
            );
        case 'permission':
            return (
                <Badge color="gray" variant="light" size="sm">
                    Izin
                </Badge>
            );
        default:
            return (
                <Badge color="gray" variant="light" size="sm">
                    Belum
                </Badge>
            );
    }
};

export default function TeacherClasses() {
    const { props } = usePage<TeacherClassesProps>();
    const { classes, selected, stats } = props;

    const statCards = [
        { label: 'Kelas diampu', value: stats.classes },
        { label: 'Slot mengajar', value: stats.slots },
        { label: 'Mapel', value: stats.subjects },
    ];

    const slotsByDay = selected
        ? [1, 2, 3, 4, 5, 6, 7]
              .map((day) => ({ day, entries: selected.slots.filter((slot) => slot.dayOfWeek === day) }))
              .filter((group) => group.entries.length > 0)
        : [];

    return (
        <TeacherLayout>
            <Head title="Kelas Saya" />

            <div className="flex flex-col gap-6">
                <div>
                    <h2 className="text-2xl font-semibold text-gray-800">Kelas Saya</h2>
                    <p className="mt-1 text-sm text-gray-500">
                        Kelas yang Anda ampu beserta siswa, mapel, dan jadwalnya.
                    </p>
                </div>

                <div className="grid gap-4 sm:grid-cols-3">
                    {statCards.map((card) => (
                        <Card key={card.label}>
                            <CardContent className="flex items-center justify-between gap-3 p-5">
                                <div>
                                    <p className="text-sm text-gray-500">{card.label}</p>
                                    <p className="mt-1 text-2xl font-semibold text-gray-800">{card.value}</p>
                                </div>
                                <span className="flex size-10 items-center justify-center rounded-lg bg-brand-50 text-brand-500">
                                    <UsersIcon className="size-5" />
                                </span>
                            </CardContent>
                        </Card>
                    ))}
                </div>

                <div className="grid gap-4 xl:grid-cols-3">
                    <Card className="h-fit">
                        <CardHeader>
                            <CardTitle>Kelas</CardTitle>
                            <CardDescription>{classes.length} kelas</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-2">
                            {classes.length === 0 ? (
                                <p className="text-sm text-gray-500">Belum ada kelas pada jadwal Anda.</p>
                            ) : (
                                classes.map((item) => (
                                    <button
                                        key={item.id}
                                        type="button"
                                        onClick={() =>
                                            router.get(
                                                '/teacher/classes',
                                                { class_id: item.id },
                                                { preserveState: true, replace: true },
                                            )
                                        }
                                        className={`w-full rounded-lg border p-3 text-left transition-colors ${
                                            item.id === selected?.id
                                                ? 'border-brand-300 bg-brand-50'
                                                : 'border-gray-100 hover:bg-gray-50'
                                        }`}
                                    >
                                        <p className="text-sm font-medium text-gray-800">{item.name}</p>
                                        <p className="mt-0.5 text-xs text-gray-500">
                                            {item.subjects} mapel · {item.slots} slot
                                        </p>
                                    </button>
                                ))
                            )}
                        </CardContent>
                    </Card>

                    <div className="flex flex-col gap-4 xl:col-span-2">
                        {!selected ? (
                            <Card>
                                <CardContent className="py-12 text-center text-sm text-gray-500">
                                    Pilih kelas dari daftar.
                                </CardContent>
                            </Card>
                        ) : (
                            <>
                                <Card>
                                    <CardHeader>
                                        <CardTitle className="flex items-center gap-2">
                                            {selected.name}
                                            {selected.homeroom && (
                                                <Badge color="primary" variant="light" size="sm">
                                                    Wali kelas
                                                </Badge>
                                            )}
                                        </CardTitle>
                                        <CardDescription>{selected.students.length} siswa aktif</CardDescription>
                                    </CardHeader>
                                    <CardContent>
                                        <div className="overflow-x-auto">
                                            <Table>
                                                <TableHeader>
                                                    <TableRow className="border-b border-gray-100">
                                                        {['NIS', 'Nama', 'Kehadiran hari ini'].map((label) => (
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
                                                    {selected.students.length === 0 ? (
                                                        <TableRow>
                                                            <TableCell
                                                                className="py-8 text-center text-sm text-gray-500"
                                                                colSpan={3}
                                                            >
                                                                Belum ada siswa aktif.
                                                            </TableCell>
                                                        </TableRow>
                                                    ) : (
                                                        selected.students.map((student) => (
                                                            <TableRow
                                                                key={student.id}
                                                                className="border-b border-gray-50 last:border-0"
                                                            >
                                                                <TableCell className="py-2 text-sm text-gray-600">
                                                                    {student.nis}
                                                                </TableCell>
                                                                <TableCell className="py-2 text-sm font-medium text-gray-800">
                                                                    {student.name}
                                                                </TableCell>
                                                                <TableCell className="py-2">
                                                                    {attendanceBadge(student.attendance)}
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
                                        <CardDescription>{selected.slots.length} slot per minggu</CardDescription>
                                    </CardHeader>
                                    <CardContent className="space-y-3">
                                        {slotsByDay.length === 0 ? (
                                            <p className="text-sm text-gray-500">Belum ada jadwal untuk kelas ini.</p>
                                        ) : (
                                            slotsByDay.map((group) => (
                                                <div key={group.day}>
                                                    <p className="mb-1 text-xs font-semibold uppercase text-gray-400">
                                                        {group.entries[0]?.day}
                                                    </p>
                                                    <div className="space-y-1.5">
                                                        {group.entries.map((slot) => (
                                                            <div
                                                                key={slot.id}
                                                                className="flex items-center justify-between gap-2 rounded-lg border border-gray-100 p-2.5"
                                                            >
                                                                <p className="truncate text-sm text-gray-700">
                                                                    {slot.subject ?? '-'}
                                                                </p>
                                                                <p className="shrink-0 text-xs text-gray-500">
                                                                    {slot.period ?? '-'} ·{' '}
                                                                    {timeLabel(slot.startsAtMinute)}–
                                                                    {timeLabel(slot.endsAtMinute)}
                                                                </p>
                                                            </div>
                                                        ))}
                                                    </div>
                                                </div>
                                            ))
                                        )}

                                        {selected.subjects.length > 0 && (
                                            <div className="flex flex-wrap gap-1 pt-2">
                                                {selected.subjects.map((subject) => (
                                                    <Badge key={subject} color="gray" variant="light" size="sm">
                                                        {subject}
                                                    </Badge>
                                                ))}
                                            </div>
                                        )}
                                    </CardContent>
                                </Card>
                            </>
                        )}
                    </div>
                </div>
            </div>
        </TeacherLayout>
    );
}
