import { Head, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { MeetingBookDialog, MeetingCompleteDialog, MeetingSlotDialog } from '@/components/school/meeting-dialogs';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { CheckCircleIcon, PlusIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { MeetingRow, PersonOption } from '@/types/school';

interface MeetingsIndexProps extends SharedProps {
    meetings: MeetingRow[];
    teachers: PersonOption[];
    students: PersonOption[];
    filters: { status: string };
    pagination: { page: number; perPage: number; total: number; lastPage: number };
    stats: { available: number; booked: number; completed: number; cancelled: number };
}

const statusBadge = (status: string) => {
    switch (status) {
        case 'booked':
            return (
                <Badge color="warning" variant="light" size="sm">
                    Dipesan
                </Badge>
            );
        case 'completed':
            return (
                <Badge color="success" variant="light" size="sm">
                    Selesai
                </Badge>
            );
        case 'cancelled':
            return (
                <Badge color="gray" variant="light" size="sm">
                    Batal
                </Badge>
            );
        default:
            return (
                <Badge color="info" variant="light" size="sm">
                    Tersedia
                </Badge>
            );
    }
};

export default function MeetingsIndex() {
    const { props } = usePage<MeetingsIndexProps>();
    const { meetings, teachers, students, filters, pagination, stats } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;
    const error = typeof props.error === 'string' ? props.error : null;
    const timezone = props.school?.timezone;

    const [slotOpen, setSlotOpen] = useState(false);
    const [booking, setBooking] = useState<MeetingRow | null>(null);
    const [completing, setCompleting] = useState<MeetingRow | null>(null);

    const formatDate = (value: string) =>
        new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short', timeZone: timezone }).format(
            new Date(value),
        );

    const visit = (page: number, status = filters.status) =>
        router.get('/school/meetings', { status, page }, { preserveState: true, replace: true });

    const statCards = [
        { label: 'Tersedia', value: stats.available },
        { label: 'Dipesan', value: stats.booked },
        { label: 'Selesai', value: stats.completed },
        { label: 'Batal', value: stats.cancelled },
    ];

    return (
        <SchoolAdminLayout>
            <Head title="Komunikasi" />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
                    <div>
                        <h2 className="text-2xl font-semibold text-gray-800">Pertemuan Orang Tua & Guru</h2>
                        <p className="mt-1 text-sm text-gray-500">Slot konsultasi, pemesanan, dan catatan hasil.</p>
                    </div>
                    <Button onClick={() => setSlotOpen(true)} disabled={teachers.length === 0}>
                        <PlusIcon className="size-4" />
                        Buat slot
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

                <Card>
                    <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                        <div>
                            <CardTitle>Slot pertemuan</CardTitle>
                            <CardDescription>{pagination.total} slot</CardDescription>
                        </div>
                        <select
                            className="h-10 rounded-[10px] border border-gray-300 bg-white px-3 text-sm"
                            value={filters.status}
                            onChange={(event) => visit(1, event.target.value)}
                            aria-label="Filter status"
                        >
                            <option value="">Semua status</option>
                            <option value="available">Tersedia</option>
                            <option value="booked">Dipesan</option>
                            <option value="completed">Selesai</option>
                            <option value="cancelled">Batal</option>
                        </select>
                    </CardHeader>
                    <CardContent>
                        <div className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow className="border-b border-gray-100">
                                        {['Guru', 'Waktu', 'Siswa', 'Agenda / catatan', 'Status', 'Aksi'].map(
                                            (label) => (
                                                <TableCell
                                                    key={label}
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
                                    {meetings.length === 0 ? (
                                        <TableRow>
                                            <TableCell className="py-10 text-center text-sm text-gray-500" colSpan={6}>
                                                Belum ada slot pertemuan.
                                            </TableCell>
                                        </TableRow>
                                    ) : (
                                        meetings.map((meeting) => (
                                            <TableRow
                                                key={meeting.id}
                                                className="border-b border-gray-50 last:border-0"
                                            >
                                                <TableCell className="py-3 text-sm font-medium text-gray-800">
                                                    {meeting.teacher ?? '-'}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {formatDate(meeting.startsAt)} – {formatDate(meeting.endsAt)}
                                                    {meeting.location && (
                                                        <span className="block text-xs text-gray-400">
                                                            {meeting.location}
                                                        </span>
                                                    )}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {meeting.student ?? '-'}
                                                </TableCell>
                                                <TableCell className="max-w-xs py-3 text-sm text-gray-600">
                                                    <p className="truncate">{meeting.agenda ?? '-'}</p>
                                                    {meeting.notes && (
                                                        <p className="truncate text-xs text-gray-400">
                                                            {meeting.notes}
                                                        </p>
                                                    )}
                                                </TableCell>
                                                <TableCell className="py-3">{statusBadge(meeting.status)}</TableCell>
                                                <TableCell className="py-3">
                                                    <div className="flex flex-wrap gap-1">
                                                        {meeting.status === 'available' && (
                                                            <Button
                                                                size="sm"
                                                                variant="outline"
                                                                onClick={() => setBooking(meeting)}
                                                                disabled={students.length === 0}
                                                            >
                                                                Pesan
                                                            </Button>
                                                        )}
                                                        {meeting.status === 'booked' && (
                                                            <>
                                                                <Button
                                                                    size="sm"
                                                                    onClick={() => setCompleting(meeting)}
                                                                >
                                                                    Selesaikan
                                                                </Button>
                                                                <Button
                                                                    size="sm"
                                                                    variant="ghost"
                                                                    onClick={() =>
                                                                        router.post(
                                                                            `/school/meetings/${meeting.id}/cancel`,
                                                                            {},
                                                                            { preserveScroll: true },
                                                                        )
                                                                    }
                                                                >
                                                                    Batalkan
                                                                </Button>
                                                            </>
                                                        )}
                                                    </div>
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

            <MeetingSlotDialog open={slotOpen} onOpenChange={setSlotOpen} teachers={teachers} />
            <MeetingBookDialog
                open={booking !== null}
                onOpenChange={(open) => !open && setBooking(null)}
                meeting={booking}
                students={students}
            />
            <MeetingCompleteDialog
                open={completing !== null}
                onOpenChange={(open) => !open && setCompleting(null)}
                meeting={completing}
            />
        </SchoolAdminLayout>
    );
}
