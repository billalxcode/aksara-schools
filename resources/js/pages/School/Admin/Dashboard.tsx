import { Head, router, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { BanknoteUndoIcon, CalendarIcon, ClockIcon, LayerIcon, UserCircleIcon, UsersIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';

interface DashboardProps extends SharedProps {
    stats: { students: number; teachers: number; classes: number; outstanding: string };
    trend: { labels: string[]; values: number[] };
    schedule: {
        class?: string;
        subject?: string;
        teacher?: string;
        period?: string;
        startsAtMinute?: number;
        endsAtMinute?: number;
    }[];
    attendance: { present: number; absent: number; late: number; sick: number; permission: number };
    announcements: { title: string; publishedAt?: string }[];
    activity: { action: string; actorType: string; createdAt: string }[];
    dueInvoices: { id: number; number?: string; student?: string; total: string; balance: string; dueOn: string }[];
    today: { label: string; iso: string };
    user: { name: string };
}

const rupiah = (value: string) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(
        Number(value),
    );

const dateLabel = (iso?: string) =>
    iso ? new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium' }).format(new Date(iso)) : '-';

const timeLabel = (minutes?: number) => {
    if (minutes === undefined) {
        return '-';
    }

    return `${String(Math.floor(minutes / 60)).padStart(2, '0')}:${String(minutes % 60).padStart(2, '0')}`;
};

const actionLabel = (action: string) => action.replaceAll('.', ' ');

export default function Dashboard() {
    const { props } = usePage<DashboardProps>();
    const { stats, trend, schedule, attendance, announcements, activity, dueInvoices, today, user, branding } = props;

    const attendanceTotal =
        attendance.present + attendance.absent + attendance.late + attendance.sick + attendance.permission;
    const attendanceRows = [
        { label: 'Hadir', value: attendance.present, color: 'bg-green-500' },
        { label: 'Terlambat', value: attendance.late, color: 'bg-amber-500' },
        { label: 'Izin', value: attendance.permission, color: 'bg-blue-500' },
        { label: 'Sakit', value: attendance.sick, color: 'bg-purple-500' },
        { label: 'Alfa', value: attendance.absent, color: 'bg-red-500' },
    ];
    const trendMax = Math.max(...trend.values, 1);

    const statCards = [
        { label: 'Siswa aktif', value: String(stats.students), icon: UserCircleIcon },
        { label: 'Guru & staff', value: String(stats.teachers), icon: UsersIcon },
        { label: 'Kelas aktif', value: String(stats.classes), icon: LayerIcon },
        { label: 'Tagihan outstanding', value: rupiah(stats.outstanding), icon: BanknoteUndoIcon },
    ];

    return (
        <SchoolAdminLayout>
            <Head title="Dashboard" />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
                    <div>
                        <p className="text-sm text-gray-500">{today.label}</p>
                        <h2 className="mt-1 text-2xl font-semibold text-gray-800">
                            Selamat datang, {user.name || 'Admin'}
                        </h2>
                        <p className="mt-1 text-sm text-gray-500">
                            Ringkasan {branding?.display_name ?? props.school?.name ?? 'sekolah'} hari ini.
                        </p>
                    </div>
                    <Badge color="gray" variant="light" size="sm">
                        <CalendarIcon className="size-3.5" />
                        Tahun ajaran berjalan
                    </Badge>
                </div>

                <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
                    {statCards.map((stat) => {
                        const Icon = stat.icon;

                        return (
                            <Card key={stat.label}>
                                <CardContent className="flex items-start justify-between gap-3 p-5">
                                    <div>
                                        <p className="text-sm text-gray-500">{stat.label}</p>
                                        <p className="mt-2 text-2xl font-semibold text-gray-800">{stat.value}</p>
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
                            <CardTitle>Pendaftaran siswa</CardTitle>
                            <CardDescription>Enam bulan terakhir</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {trend.values.every((value) => value === 0) ? (
                                <p className="text-sm text-gray-500">Belum ada siswa baru pada periode ini.</p>
                            ) : (
                                <div className="flex h-44 items-end gap-4">
                                    {trend.values.map((value, index) => (
                                        <div
                                            key={trend.labels[index]}
                                            className="flex h-full flex-1 flex-col items-center justify-end gap-2"
                                        >
                                            <span className="text-xs font-medium text-gray-600">{value}</span>
                                            <div
                                                className="w-full rounded-t-md bg-brand-500"
                                                style={{ height: `${Math.max((value / trendMax) * 100, 4)}%` }}
                                            />
                                            <span className="text-xs text-gray-500">{trend.labels[index]}</span>
                                        </div>
                                    ))}
                                </div>
                            )}
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Kehadiran hari ini</CardTitle>
                            <CardDescription>{attendanceTotal} catatan</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-3">
                            {attendanceTotal === 0 ? (
                                <p className="text-sm text-gray-500">Belum ada catatan kehadiran hari ini.</p>
                            ) : (
                                attendanceRows.map((row) => (
                                    <div key={row.label}>
                                        <div className="mb-1 flex items-center justify-between text-sm">
                                            <span className="text-gray-600">{row.label}</span>
                                            <span className="font-medium text-gray-800">{row.value}</span>
                                        </div>
                                        <div className="h-2 overflow-hidden rounded-full bg-gray-100">
                                            <div
                                                className={`h-full ${row.color}`}
                                                style={{ width: `${(row.value / attendanceTotal) * 100}%` }}
                                            />
                                        </div>
                                    </div>
                                ))
                            )}
                        </CardContent>
                    </Card>
                </div>

                <div className="grid gap-4 xl:grid-cols-2">
                    <Card>
                        <CardHeader>
                            <CardTitle>Jadwal hari ini</CardTitle>
                            <CardDescription>Aktivitas mengajar terdekat</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-3">
                            {schedule.length === 0 ? (
                                <p className="text-sm text-gray-500">Tidak ada jadwal hari ini.</p>
                            ) : (
                                schedule.map((item, index) => (
                                    <div
                                        key={`${item.class}-${index}`}
                                        className="flex items-start gap-3 rounded-lg border border-gray-100 p-3"
                                    >
                                        <span className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-gray-50 text-gray-500">
                                            <ClockIcon className="size-4" />
                                        </span>
                                        <div className="min-w-0 flex-1">
                                            <p className="truncate text-sm font-medium text-gray-800">
                                                {item.subject ?? 'Mata pelajaran'} - {item.class ?? 'Kelas'}
                                            </p>
                                            <p className="text-xs text-gray-500">
                                                {item.teacher || 'Guru'} · {item.period ?? 'Period'} ·{' '}
                                                {timeLabel(item.startsAtMinute)}–{timeLabel(item.endsAtMinute)}
                                            </p>
                                        </div>
                                    </div>
                                ))
                            )}
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Tagihan jatuh tempo</CardTitle>
                            <CardDescription>Invoice yang perlu ditindaklanjuti</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-3">
                            {dueInvoices.length === 0 ? (
                                <p className="text-sm text-gray-500">Tidak ada tagihan outstanding.</p>
                            ) : (
                                dueInvoices.map((invoice) => (
                                    <div
                                        key={invoice.id}
                                        className="flex items-center justify-between gap-3 rounded-lg border border-gray-100 p-3"
                                    >
                                        <div className="min-w-0">
                                            <p className="truncate text-sm font-medium text-gray-800">
                                                {invoice.number ?? `Invoice #${invoice.id}`}
                                            </p>
                                            <p className="text-xs text-gray-500">
                                                {invoice.student ?? 'Siswa'} · jatuh tempo {dateLabel(invoice.dueOn)}
                                            </p>
                                        </div>
                                        <div className="text-right">
                                            <p className="text-sm font-semibold text-gray-800">
                                                {rupiah(invoice.balance)}
                                            </p>
                                            {invoice.dueOn < today.iso && (
                                                <Badge color="error" variant="light" size="sm">
                                                    Lewat
                                                </Badge>
                                            )}
                                        </div>
                                    </div>
                                ))
                            )}
                        </CardContent>
                    </Card>
                </div>

                <div className="grid gap-4 xl:grid-cols-3">
                    <Card>
                        <CardHeader>
                            <CardTitle>Pengumuman</CardTitle>
                            <CardDescription>Terbaru untuk sekolah</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-3">
                            {announcements.length === 0 ? (
                                <p className="text-sm text-gray-500">Belum ada pengumuman.</p>
                            ) : (
                                announcements.map((announcement) => (
                                    <div key={announcement.title} className="rounded-lg border border-gray-100 p-3">
                                        <p className="text-sm font-medium text-gray-800">{announcement.title}</p>
                                        <p className="mt-1 text-xs text-gray-500">
                                            {dateLabel(announcement.publishedAt)}
                                        </p>
                                    </div>
                                ))
                            )}
                        </CardContent>
                    </Card>

                    <Card className="xl:col-span-2">
                        <CardHeader>
                            <CardTitle>Aktivitas terbaru</CardTitle>
                            <CardDescription>Jejak perubahan terakhir di sekolah</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-2">
                            {activity.length === 0 ? (
                                <p className="text-sm text-gray-500">Belum ada aktivitas tercatat.</p>
                            ) : (
                                activity.map((entry, index) => (
                                    <div
                                        key={`${entry.createdAt}-${index}`}
                                        className="flex items-center justify-between gap-3 border-b border-gray-50 pb-2 last:border-0"
                                    >
                                        <div className="flex min-w-0 items-center gap-2">
                                            <span className="size-1.5 shrink-0 rounded-full bg-brand-500" />
                                            <span className="truncate text-sm capitalize text-gray-700">
                                                {actionLabel(entry.action)}
                                            </span>
                                        </div>
                                        <span className="shrink-0 text-xs text-gray-400">
                                            {dateLabel(entry.createdAt)}
                                        </span>
                                    </div>
                                ))
                            )}
                        </CardContent>
                    </Card>
                </div>

                <Card>
                    <CardHeader>
                        <CardTitle>Aksi cepat</CardTitle>
                        <CardDescription>Pekerjaan yang sering dilakukan admin</CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-wrap gap-2">
                        <Button variant="outline" onClick={() => router.visit('/account/school')}>
                            <UserCircleIcon className="size-4" />
                            Profil sekolah
                        </Button>
                        <Button variant="outline" disabled>
                            Tambah siswa
                        </Button>
                        <Button variant="outline" disabled>
                            Buat tagihan
                        </Button>
                        <Button variant="outline" disabled>
                            Kirim pengumuman
                        </Button>
                    </CardContent>
                </Card>
            </div>
        </SchoolAdminLayout>
    );
}
