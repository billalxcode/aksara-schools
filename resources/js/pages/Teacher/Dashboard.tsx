import { Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { CalendarIcon, ChatIcon, CheckCircleIcon, ClockIcon, TaskIcon, UsersIcon } from '@/icons';
import TeacherLayout from '@/layouts/teacher-layout';
import type { SharedProps } from '@/types/app';

interface TeacherDashboardProps extends SharedProps {
    teacher: { name: string; employeeNumber: string };
    today: { label: string; dayOfWeek: number };
    stats: { slots: number; classes: number; students: number; pendingGrading: number };
    schedule: {
        id: number;
        classId: number;
        class?: string;
        subject?: string;
        period?: string;
        startsAtMinute?: number;
        endsAtMinute?: number;
    }[];
    classes: { id: number; name: string; students: number }[];
    attendance: { missing: number; recorded: number };
    announcements: { id: number; title: string; publishedAt?: string }[];
    substitutes: { id: number; date: string; scheduleId: number }[];
}

const timeLabel = (minutes?: number) => {
    if (minutes === undefined) {
        return '-';
    }

    return `${String(Math.floor(minutes / 60)).padStart(2, '0')}:${String(minutes % 60).padStart(2, '0')}`;
};

const dateLabel = (value?: string) =>
    value ? new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium' }).format(new Date(value)) : '-';

export default function TeacherDashboard() {
    const { props } = usePage<TeacherDashboardProps>();
    const { teacher, today, stats, schedule, classes, attendance, announcements, substitutes } = props;

    const statCards = [
        { label: 'Slot hari ini', value: stats.slots, icon: CalendarIcon },
        { label: 'Kelas diampu', value: stats.classes, icon: UsersIcon },
        { label: 'Siswa', value: stats.students, icon: UsersIcon },
        { label: 'Belum dinilai', value: stats.pendingGrading, icon: TaskIcon },
    ];
    const totalAttendance = attendance.missing + attendance.recorded;

    return (
        <TeacherLayout>
            <Head title="Dashboard Guru" />

            <div className="flex flex-col gap-6">
                <div>
                    <p className="text-sm text-gray-500">{today.label}</p>
                    <h2 className="mt-1 text-2xl font-semibold text-gray-800">Selamat datang, {teacher.name}</h2>
                    <p className="mt-1 text-sm text-gray-500">Ringkasan mengajar hari ini.</p>
                </div>

                <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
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
                        <CardHeader>
                            <CardTitle>Jadwal hari ini</CardTitle>
                            <CardDescription>{schedule.length} slot mengajar</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-3">
                            {schedule.length === 0 ? (
                                <p className="text-sm text-gray-500">Tidak ada jadwal hari ini.</p>
                            ) : (
                                schedule.map((entry) => (
                                    <div
                                        key={entry.id}
                                        className="flex items-start justify-between gap-3 rounded-lg border border-gray-100 p-3"
                                    >
                                        <div className="flex min-w-0 items-start gap-3">
                                            <span className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-gray-50 text-gray-500">
                                                <ClockIcon className="size-4" />
                                            </span>
                                            <div className="min-w-0">
                                                <p className="truncate text-sm font-medium text-gray-800">
                                                    {entry.subject ?? 'Mapel'} · {entry.class ?? 'Kelas'}
                                                </p>
                                                <p className="text-xs text-gray-500">
                                                    {entry.period ?? 'Period'} · {timeLabel(entry.startsAtMinute)}–
                                                    {timeLabel(entry.endsAtMinute)}
                                                </p>
                                            </div>
                                        </div>
                                        <Button size="sm" variant="outline" disabled>
                                            Isi absensi
                                        </Button>
                                    </div>
                                ))
                            )}
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Kelas saya</CardTitle>
                            <CardDescription>{classes.length} kelas diampu</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-2">
                            {classes.length === 0 ? (
                                <p className="text-sm text-gray-500">Belum ada kelas pada jadwal.</p>
                            ) : (
                                classes.map((item) => (
                                    <div
                                        key={item.id}
                                        className="flex items-center justify-between gap-2 rounded-lg border border-gray-100 p-3"
                                    >
                                        <span className="text-sm font-medium text-gray-800">{item.name}</span>
                                        <Badge color="gray" variant="light" size="sm">
                                            {item.students} siswa
                                        </Badge>
                                    </div>
                                ))
                            )}
                        </CardContent>
                    </Card>
                </div>

                <div className="grid gap-4 xl:grid-cols-3">
                    <Card>
                        <CardHeader>
                            <CardTitle>Absensi hari ini</CardTitle>
                            <CardDescription>
                                {attendance.recorded}/{totalAttendance} slot tercatat
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            <div className="h-2 overflow-hidden rounded-full bg-gray-100">
                                <div
                                    className="h-full rounded-full bg-brand-500"
                                    style={{
                                        width: `${totalAttendance > 0 ? (attendance.recorded / totalAttendance) * 100 : 0}%`,
                                    }}
                                />
                            </div>
                            <p className="mt-3 text-sm text-gray-600">
                                {attendance.missing === 0
                                    ? 'Semua slot sudah diisi.'
                                    : `${attendance.missing} slot belum diisi absensinya.`}
                            </p>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Pengumuman</CardTitle>
                            <CardDescription>Terbaru dari sekolah</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-2">
                            {announcements.length === 0 ? (
                                <p className="text-sm text-gray-500">Belum ada pengumuman.</p>
                            ) : (
                                announcements.map((announcement) => (
                                    <div key={announcement.id} className="rounded-lg border border-gray-100 p-3">
                                        <p className="text-sm font-medium text-gray-800">{announcement.title}</p>
                                        <p className="mt-1 text-xs text-gray-500">
                                            {dateLabel(announcement.publishedAt)}
                                        </p>
                                    </div>
                                ))
                            )}
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Guru pengganti</CardTitle>
                            <CardDescription>Penugasan yang menunggu Anda</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-2">
                            {substitutes.length === 0 ? (
                                <p className="text-sm text-gray-500">Tidak ada penugasan pengganti.</p>
                            ) : (
                                substitutes.map((substitute) => (
                                    <div
                                        key={substitute.id}
                                        className="flex items-center justify-between gap-2 rounded-lg border border-gray-100 p-3"
                                    >
                                        <span className="text-sm text-gray-700">{substitute.date}</span>
                                        <Button size="sm" variant="outline" disabled>
                                            Tandai selesai
                                        </Button>
                                    </div>
                                ))
                            )}
                        </CardContent>
                    </Card>
                </div>

                <Card>
                    <CardHeader>
                        <CardTitle>Aksi cepat</CardTitle>
                        <CardDescription>Pekerjaan yang sering dilakukan guru</CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-wrap gap-2">
                        <Button variant="outline" disabled>
                            <TaskIcon className="size-4" />
                            Buat tugas
                        </Button>
                        <Button variant="outline" disabled>
                            <CheckCircleIcon className="size-4" />
                            Isi absensi
                        </Button>
                        <Button variant="outline" disabled>
                            <ChatIcon className="size-4" />
                            Kirim pesan
                        </Button>
                    </CardContent>
                </Card>
            </div>
        </TeacherLayout>
    );
}
