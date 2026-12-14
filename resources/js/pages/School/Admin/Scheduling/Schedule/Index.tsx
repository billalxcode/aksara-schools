import { Head, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { ScheduleFormDialog } from '@/components/school/schedule-form-dialog';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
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
import { CalendarIcon, CheckCircleIcon, ClockIcon, PlusIcon, TrashBinIcon, UsersIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { PersonOption, ScheduleEntry, SubjectOption, TimetablePeriodOption } from '@/types/school';

interface ScheduleIndexProps extends SharedProps {
    classes: PersonOption[];
    teachers: PersonOption[];
    subjects: SubjectOption[];
    periods: TimetablePeriodOption[];
    entries: ScheduleEntry[];
    filters: { classId: number; teacherId: number };
    stats: { slots: number; subjects: number; teachers: number };
}

const days = [
    { value: 1, label: 'Senin' },
    { value: 2, label: 'Selasa' },
    { value: 3, label: 'Rabu' },
    { value: 4, label: 'Kamis' },
    { value: 5, label: 'Jumat' },
    { value: 6, label: 'Sabtu' },
];

const selectClass =
    'h-10 rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

const timeLabel = (minutes: number) =>
    `${String(Math.floor(minutes / 60)).padStart(2, '0')}:${String(minutes % 60).padStart(2, '0')}`;

export default function ScheduleIndex() {
    const { props } = usePage<ScheduleIndexProps>();
    const { classes, teachers, subjects, periods, entries, filters, stats } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;

    const [dialogOpen, setDialogOpen] = useState(false);
    const [deleting, setDeleting] = useState<ScheduleEntry | null>(null);

    const visit = (overrides: { class_id?: string; teacher_id?: string } = {}) => {
        router.get(
            '/school/schedule',
            {
                class_id: overrides.class_id ?? String(filters.classId ?? ''),
                teacher_id: overrides.teacher_id ?? String(filters.teacherId ?? ''),
            },
            { preserveState: true, replace: true },
        );
    };

    const statCards = [
        { label: 'Slot minggu ini', value: stats.slots, icon: CalendarIcon },
        { label: 'Mapel terjadwal', value: stats.subjects, icon: ClockIcon },
        { label: 'Guru terlibat', value: stats.teachers, icon: UsersIcon },
    ];

    return (
        <SchoolAdminLayout>
            <Head title="Jadwal" />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
                    <div>
                        <h2 className="text-2xl font-semibold text-gray-800">Jadwal</h2>
                        <p className="mt-1 text-sm text-gray-500">
                            Timetable mingguan per kelas dengan cek bentrok kelas dan guru.
                        </p>
                    </div>
                    <div className="flex flex-wrap gap-2">
                        <Button variant="outline" onClick={() => window.print()}>
                            Cetak
                        </Button>
                        <Button
                            onClick={() => setDialogOpen(true)}
                            disabled={
                                classes.length === 0 ||
                                teachers.length === 0 ||
                                subjects.length === 0 ||
                                periods.length === 0
                            }
                        >
                            <PlusIcon className="size-4" />
                            Tambah slot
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

                <Card>
                    <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                        <div>
                            <CardTitle>Timetable</CardTitle>
                            <CardDescription>Pilih kelas atau guru untuk memfilter.</CardDescription>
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
                                value={filters.teacherId}
                                onChange={(event) => visit({ teacher_id: event.target.value })}
                                aria-label="Filter guru"
                            >
                                <option value={0}>Semua guru</option>
                                {teachers.map((option) => (
                                    <option key={option.id} value={option.id}>
                                        {option.name}
                                    </option>
                                ))}
                            </select>
                        </div>
                    </CardHeader>
                    <CardContent>
                        {periods.length === 0 ? (
                            <p className="py-8 text-center text-sm text-gray-500">
                                Belum ada period. Buat period terlebih dahulu.
                            </p>
                        ) : (
                            <div className="overflow-x-auto">
                                <table className="min-w-full border-separate border-spacing-0">
                                    <thead>
                                        <tr>
                                            <th className="sticky left-0 z-1 min-w-28 border-b border-gray-100 bg-white px-3 py-2 text-left text-xs font-medium uppercase text-gray-500">
                                                Jam
                                            </th>
                                            {days.map((day) => (
                                                <th
                                                    key={day.value}
                                                    className="min-w-36 border-b border-gray-100 px-3 py-2 text-left text-xs font-medium uppercase text-gray-500"
                                                >
                                                    {day.label}
                                                </th>
                                            ))}
                                        </tr>
                                    </thead>
                                    <tbody>
                                        {periods.map((period) => (
                                            <tr key={period.id}>
                                                <td className="sticky left-0 z-1 border-b border-gray-50 bg-white px-3 py-2 align-top">
                                                    <p className="text-sm font-medium text-gray-700">{period.name}</p>
                                                    <p className="text-xs text-gray-400">
                                                        {timeLabel(period.startsAtMinute)}–
                                                        {timeLabel(period.endsAtMinute)}
                                                    </p>
                                                </td>
                                                {period.isBreak ? (
                                                    <td
                                                        colSpan={days.length}
                                                        className="border-b border-gray-50 px-3 py-2 text-center text-xs text-gray-400"
                                                    >
                                                        Istirahat
                                                    </td>
                                                ) : (
                                                    days.map((day) => {
                                                        const cell = entries.filter(
                                                            (entry) =>
                                                                entry.dayOfWeek === day.value &&
                                                                entry.periodId === period.id,
                                                        );

                                                        return (
                                                            <td
                                                                key={day.value}
                                                                className="border-b border-gray-50 px-1.5 py-1.5 align-top"
                                                            >
                                                                {cell.length === 0 ? (
                                                                    <span className="block px-2 py-1 text-xs text-gray-300">
                                                                        -
                                                                    </span>
                                                                ) : (
                                                                    <div className="space-y-1">
                                                                        {cell.map((entry) => (
                                                                            <div
                                                                                key={entry.id}
                                                                                className="group rounded-md bg-brand-50 px-2 py-1.5"
                                                                            >
                                                                                <div className="flex items-start justify-between gap-1">
                                                                                    <p className="text-xs font-semibold text-brand-700">
                                                                                        {entry.subject ?? 'Mapel'}
                                                                                    </p>
                                                                                    <button
                                                                                        type="button"
                                                                                        aria-label="Hapus slot"
                                                                                        className="text-brand-400 opacity-0 transition-opacity hover:text-brand-700 group-hover:opacity-100"
                                                                                        onClick={() =>
                                                                                            setDeleting(entry)
                                                                                        }
                                                                                    >
                                                                                        <TrashBinIcon className="size-3.5" />
                                                                                    </button>
                                                                                </div>
                                                                                <p className="text-[11px] text-brand-600">
                                                                                    {entry.teacher}
                                                                                </p>
                                                                            </div>
                                                                        ))}
                                                                    </div>
                                                                )}
                                                            </td>
                                                        );
                                                    })
                                                )}
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        )}
                    </CardContent>
                </Card>
            </div>

            <ScheduleFormDialog
                open={dialogOpen}
                onOpenChange={setDialogOpen}
                classes={classes}
                teachers={teachers}
                subjects={subjects}
                periods={periods}
            />

            <Dialog open={deleting !== null} onOpenChange={(open) => !open && setDeleting(null)}>
                <DialogContent className="max-w-md">
                    <DialogHeader>
                        <DialogTitle>Hapus slot jadwal?</DialogTitle>
                        <DialogDescription>
                            {deleting?.subject ?? 'Slot'} pada {deleting?.period ?? 'jam ini'} akan dihapus dari
                            timetable.
                        </DialogDescription>
                    </DialogHeader>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setDeleting(null)}>
                            Batal
                        </Button>
                        <Button
                            variant="destructive"
                            onClick={() => {
                                if (!deleting) {
                                    return;
                                }
                                router.post(
                                    `/school/schedule/${deleting.id}/destroy`,
                                    {},
                                    {
                                        preserveScroll: true,
                                        onSuccess: () => setDeleting(null),
                                    },
                                );
                            }}
                        >
                            Hapus
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </SchoolAdminLayout>
    );
}
