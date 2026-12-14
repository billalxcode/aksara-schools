import { Head, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { EventDialog, RegistrationDialog } from '@/components/school/event-dialogs';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { CheckCircleIcon, PlusIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { EventDetail, EventRegistrationRow, EventRow, PersonOption } from '@/types/school';

interface EventsIndexProps extends SharedProps {
    events: EventRow[];
    event?: EventDetail | null;
    registrations: EventRegistrationRow[];
    students: PersonOption[];
    teachers: PersonOption[];
    staff: PersonOption[];
    filters: { status: string; eventId: number };
    pagination: { page: number; perPage: number; total: number; lastPage: number };
    stats: { draft: number; published: number; cancelled: number };
}

const eventStatusBadge = (status: string) => {
    switch (status) {
        case 'published':
            return (
                <Badge color="success" variant="light" size="sm">
                    Terbit
                </Badge>
            );
        case 'cancelled':
            return (
                <Badge color="error" variant="light" size="sm">
                    Batal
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
                    Draft
                </Badge>
            );
    }
};

const registrationStatusBadge = (status: string) => {
    switch (status) {
        case 'attended':
            return (
                <Badge color="success" variant="light" size="sm">
                    Hadir
                </Badge>
            );
        case 'cancelled':
            return (
                <Badge color="gray" variant="light" size="sm">
                    Batal
                </Badge>
            );
        case 'waitlisted':
            return (
                <Badge color="warning" variant="light" size="sm">
                    Waitlist
                </Badge>
            );
        default:
            return (
                <Badge color="info" variant="light" size="sm">
                    Terdaftar
                </Badge>
            );
    }
};

export default function EventsIndex() {
    const { props } = usePage<EventsIndexProps>();
    const { events, event, registrations, students, teachers, staff, filters, pagination, stats } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;
    const error = typeof props.error === 'string' ? props.error : null;
    const timezone = props.school?.timezone;

    const [eventOpen, setEventOpen] = useState(false);
    const [registrationOpen, setRegistrationOpen] = useState(false);

    const formatDate = (value: string) =>
        new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short', timeZone: timezone }).format(
            new Date(value),
        );

    const visit = (page: number, overrides: { status?: string; event_id?: string } = {}) =>
        router.get(
            '/school/events',
            {
                status: overrides.status ?? filters.status,
                event_id: overrides.event_id ?? String(filters.eventId ?? ''),
                page,
            },
            { preserveState: true, replace: true },
        );

    const statCards = [
        { label: 'Draft', value: stats.draft },
        { label: 'Terbit', value: stats.published },
        { label: 'Batal', value: stats.cancelled },
    ];

    return (
        <SchoolAdminLayout>
            <Head title="Komunikasi" />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
                    <div>
                        <h2 className="text-2xl font-semibold text-gray-800">Event Sekolah</h2>
                        <p className="mt-1 text-sm text-gray-500">Kelola event, kapasitas, dan pendaftaran peserta.</p>
                    </div>
                    <Button onClick={() => setEventOpen(true)}>
                        <PlusIcon className="size-4" />
                        Buat event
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
                    {statCards.map((card) => (
                        <Card key={card.label}>
                            <CardContent className="p-5">
                                <p className="text-sm text-gray-500">{card.label}</p>
                                <p className="mt-1 text-2xl font-semibold text-gray-800">{card.value}</p>
                            </CardContent>
                        </Card>
                    ))}
                </div>

                <div className="grid gap-4 xl:grid-cols-3">
                    <Card>
                        <CardHeader className="flex flex-row items-center justify-between gap-2">
                            <div>
                                <CardTitle>Daftar event</CardTitle>
                                <CardDescription>{pagination.total} event</CardDescription>
                            </div>
                            <select
                                className="h-9 rounded-lg border border-gray-300 bg-white px-2 text-sm"
                                value={filters.status}
                                onChange={(event) => visit(1, { status: event.target.value })}
                                aria-label="Filter status"
                            >
                                <option value="">Semua</option>
                                <option value="draft">Draft</option>
                                <option value="published">Terbit</option>
                                <option value="cancelled">Batal</option>
                            </select>
                        </CardHeader>
                        <CardContent className="space-y-2">
                            {events.length === 0 ? (
                                <p className="text-sm text-gray-500">Belum ada event.</p>
                            ) : (
                                events.map((item) => (
                                    <button
                                        key={item.id}
                                        type="button"
                                        onClick={() => visit(pagination.page, { event_id: String(item.id) })}
                                        className={`w-full rounded-lg border p-3 text-left transition-colors ${
                                            item.id === event?.id
                                                ? 'border-brand-300 bg-brand-50'
                                                : 'border-gray-100 hover:bg-gray-50'
                                        }`}
                                    >
                                        <div className="flex items-start justify-between gap-2">
                                            <p className="line-clamp-2 text-sm font-medium text-gray-800">
                                                {item.title}
                                            </p>
                                            {eventStatusBadge(item.status)}
                                        </div>
                                        <p className="mt-1 text-xs text-gray-500">{formatDate(item.startsAt)}</p>
                                        <p className="text-xs text-gray-400">
                                            {item.tickets} tiket{item.capacity ? ` / ${item.capacity}` : ''}
                                        </p>
                                    </button>
                                ))
                            )}

                            <div className="flex items-center justify-between pt-2">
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

                    <Card className="xl:col-span-2">
                        <CardHeader>
                            <CardTitle>Detail event</CardTitle>
                            <CardDescription>Pendaftaran dan status peserta</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {!event ? (
                                <p className="py-10 text-center text-sm text-gray-500">Pilih event dari daftar.</p>
                            ) : (
                                <div className="flex flex-col gap-4">
                                    <div className="flex flex-col justify-between gap-2 sm:flex-row sm:items-start">
                                        <div>
                                            <h3 className="text-lg font-semibold text-gray-800">{event.title}</h3>
                                            <p className="mt-1 text-xs text-gray-500">
                                                {formatDate(event.startsAt)} – {formatDate(event.endsAt)} ·{' '}
                                                {event.location ?? 'Tanpa lokasi'}
                                            </p>
                                        </div>
                                        <div className="flex items-center gap-2">
                                            {eventStatusBadge(event.status)}
                                            {event.status === 'draft' && (
                                                <Button
                                                    size="sm"
                                                    onClick={() =>
                                                        router.post(
                                                            `/school/events/${event.id}/publish`,
                                                            {},
                                                            { preserveScroll: true },
                                                        )
                                                    }
                                                >
                                                    Terbitkan
                                                </Button>
                                            )}
                                            {event.status === 'published' && (
                                                <Button
                                                    size="sm"
                                                    variant="outline"
                                                    onClick={() => setRegistrationOpen(true)}
                                                >
                                                    Daftarkan peserta
                                                </Button>
                                            )}
                                        </div>
                                    </div>

                                    {event.description && (
                                        <p className="rounded-lg bg-gray-50 p-4 text-sm text-gray-700">
                                            {event.description}
                                        </p>
                                    )}

                                    {event.capacity !== undefined && (
                                        <div>
                                            <div className="mb-1 flex items-center justify-between text-sm">
                                                <span className="text-gray-500">Kapasitas</span>
                                                <span className="font-medium text-gray-800">
                                                    {event.tickets}/{event.capacity}
                                                </span>
                                            </div>
                                            <div className="h-2 overflow-hidden rounded-full bg-gray-100">
                                                <div
                                                    className="h-full rounded-full bg-brand-500"
                                                    style={{
                                                        width: `${Math.min((event.tickets / Math.max(event.capacity, 1)) * 100, 100)}%`,
                                                    }}
                                                />
                                            </div>
                                        </div>
                                    )}

                                    <div className="overflow-x-auto">
                                        <Table>
                                            <TableHeader>
                                                <TableRow className="border-b border-gray-100">
                                                    {['Peserta', 'Tiket', 'Status', 'Terdaftar', 'Aksi'].map(
                                                        (label) => (
                                                            <TableCell
                                                                key={label}
                                                                isHeader
                                                                className="py-2 text-left text-xs uppercase text-gray-500"
                                                            >
                                                                {label}
                                                            </TableCell>
                                                        ),
                                                    )}
                                                </TableRow>
                                            </TableHeader>
                                            <TableBody>
                                                {registrations.length === 0 ? (
                                                    <TableRow>
                                                        <TableCell
                                                            className="py-6 text-center text-sm text-gray-500"
                                                            colSpan={5}
                                                        >
                                                            Belum ada peserta terdaftar.
                                                        </TableCell>
                                                    </TableRow>
                                                ) : (
                                                    registrations.map((registration) => (
                                                        <TableRow
                                                            key={registration.id}
                                                            className="border-b border-gray-50 last:border-0"
                                                        >
                                                            <TableCell className="py-2 text-sm text-gray-800">
                                                                {registration.attendee || '-'}
                                                            </TableCell>
                                                            <TableCell className="py-2 text-sm text-gray-600">
                                                                {registration.tickets}
                                                            </TableCell>
                                                            <TableCell className="py-2">
                                                                {registrationStatusBadge(registration.status)}
                                                            </TableCell>
                                                            <TableCell className="py-2 text-sm text-gray-500">
                                                                {formatDate(registration.registeredAt)}
                                                            </TableCell>
                                                            <TableCell className="py-2">
                                                                {registration.status === 'registered' && (
                                                                    <div className="flex gap-1">
                                                                        <Button
                                                                            size="sm"
                                                                            variant="outline"
                                                                            onClick={() =>
                                                                                router.post(
                                                                                    `/school/events/registrations/${registration.id}/attend`,
                                                                                    {},
                                                                                    { preserveScroll: true },
                                                                                )
                                                                            }
                                                                        >
                                                                            Hadir
                                                                        </Button>
                                                                        <Button
                                                                            size="sm"
                                                                            variant="ghost"
                                                                            onClick={() =>
                                                                                router.post(
                                                                                    `/school/events/registrations/${registration.id}/cancel`,
                                                                                    {},
                                                                                    { preserveScroll: true },
                                                                                )
                                                                            }
                                                                        >
                                                                            Batal
                                                                        </Button>
                                                                    </div>
                                                                )}
                                                            </TableCell>
                                                        </TableRow>
                                                    ))
                                                )}
                                            </TableBody>
                                        </Table>
                                    </div>
                                </div>
                            )}
                        </CardContent>
                    </Card>
                </div>
            </div>

            <EventDialog open={eventOpen} onOpenChange={setEventOpen} />
            {event && (
                <RegistrationDialog
                    open={registrationOpen}
                    onOpenChange={setRegistrationOpen}
                    eventID={event.id}
                    students={students}
                    teachers={teachers}
                    staff={staff}
                />
            )}
        </SchoolAdminLayout>
    );
}
