import { Head, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { AnnouncementFormDialog } from '@/components/school/announcement-form-dialog';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { CheckCircleIcon, PlusIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { AnnouncementDetail, AnnouncementRow, MemberOption } from '@/types/school';

interface AnnouncementsIndexProps extends SharedProps {
    announcements: AnnouncementRow[];
    announcement?: AnnouncementDetail | null;
    members: MemberOption[];
    filters: { status: string; announcementId: number };
    pagination: { page: number; perPage: number; total: number; lastPage: number };
    stats: { draft: number; published: number; archived: number };
}

const dateLabel = (value?: string) =>
    value ? new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(value)) : '-';

const statusBadge = (status: string) =>
    status === 'published' ? (
        <Badge color="success" variant="light" size="sm">
            Terbit
        </Badge>
    ) : status === 'archived' ? (
        <Badge color="gray" variant="light" size="sm">
            Arsip
        </Badge>
    ) : (
        <Badge color="warning" variant="light" size="sm">
            Draft
        </Badge>
    );

export default function AnnouncementsIndex() {
    const { props } = usePage<AnnouncementsIndexProps>();
    const { announcements, announcement, members, filters, pagination, stats } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;
    const error = typeof props.error === 'string' ? props.error : null;

    const [dialogOpen, setDialogOpen] = useState(false);

    const visit = (page: number, overrides: { status?: string; announcement_id?: string } = {}) =>
        router.get(
            '/school/announcements',
            {
                status: overrides.status ?? filters.status,
                announcement_id: overrides.announcement_id ?? String(filters.announcementId ?? ''),
                page,
            },
            { preserveState: true, replace: true },
        );

    const statCards = [
        { label: 'Draft', value: stats.draft },
        { label: 'Terbit', value: stats.published },
        { label: 'Arsip', value: stats.archived },
    ];

    return (
        <SchoolAdminLayout>
            <Head title="Komunikasi" />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
                    <div>
                        <h2 className="text-2xl font-semibold text-gray-800">Pengumuman</h2>
                        <p className="mt-1 text-sm text-gray-500">
                            Tulis, terbitkan, dan pantau status baca pengumuman sekolah.
                        </p>
                    </div>
                    <Button onClick={() => setDialogOpen(true)}>
                        <PlusIcon className="size-4" />
                        Tulis pengumuman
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
                                <CardTitle>Daftar</CardTitle>
                                <CardDescription>{pagination.total} pengumuman</CardDescription>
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
                                <option value="archived">Arsip</option>
                            </select>
                        </CardHeader>
                        <CardContent className="space-y-2">
                            {announcements.length === 0 ? (
                                <p className="text-sm text-gray-500">Belum ada pengumuman.</p>
                            ) : (
                                announcements.map((item) => (
                                    <button
                                        key={item.id}
                                        type="button"
                                        onClick={() => visit(pagination.page, { announcement_id: String(item.id) })}
                                        className={`w-full rounded-lg border p-3 text-left transition-colors ${
                                            item.id === announcement?.id
                                                ? 'border-brand-300 bg-brand-50'
                                                : 'border-gray-100 hover:bg-gray-50'
                                        }`}
                                    >
                                        <div className="flex items-start justify-between gap-2">
                                            <p className="line-clamp-2 text-sm font-medium text-gray-800">
                                                {item.title}
                                            </p>
                                            {statusBadge(item.status)}
                                        </div>
                                        <div className="mt-1 flex items-center gap-1">
                                            {item.pinned && (
                                                <Badge color="info" variant="light" size="sm">
                                                    Pin
                                                </Badge>
                                            )}
                                            {item.urgent && (
                                                <Badge color="error" variant="light" size="sm">
                                                    Penting
                                                </Badge>
                                            )}
                                            <span className="text-xs text-gray-400">{dateLabel(item.publishedAt)}</span>
                                        </div>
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
                            <CardTitle>Detail pengumuman</CardTitle>
                            <CardDescription>Status baca penerima</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {!announcement ? (
                                <p className="py-10 text-center text-sm text-gray-500">Pilih pengumuman dari daftar.</p>
                            ) : (
                                <div className="flex flex-col gap-4">
                                    <div className="flex flex-col justify-between gap-2 sm:flex-row sm:items-start">
                                        <div>
                                            <h3 className="text-lg font-semibold text-gray-800">
                                                {announcement.title}
                                            </h3>
                                            <p className="mt-1 text-xs text-gray-500">
                                                {statusBadge(announcement.status)} ·{' '}
                                                {dateLabel(announcement.publishedAt)}
                                            </p>
                                        </div>
                                        {announcement.status === 'draft' && (
                                            <Button
                                                size="sm"
                                                onClick={() =>
                                                    router.post(
                                                        `/school/announcements/${announcement.id}/publish`,
                                                        {},
                                                        { preserveScroll: true },
                                                    )
                                                }
                                            >
                                                Terbitkan
                                            </Button>
                                        )}
                                    </div>

                                    <p className="whitespace-pre-line rounded-lg bg-gray-50 p-4 text-sm text-gray-700">
                                        {announcement.body}
                                    </p>

                                    <div>
                                        <div className="mb-1 flex items-center justify-between text-sm">
                                            <span className="text-gray-500">Sudah dibaca</span>
                                            <span className="font-medium text-gray-800">
                                                {announcement.readCount}/{announcement.totalRecipients}
                                            </span>
                                        </div>
                                        <div className="h-2 overflow-hidden rounded-full bg-gray-100">
                                            <div
                                                className="h-full rounded-full bg-brand-500"
                                                style={{
                                                    width: `${announcement.totalRecipients > 0 ? (announcement.readCount / announcement.totalRecipients) * 100 : 0}%`,
                                                }}
                                            />
                                        </div>
                                    </div>

                                    <div className="overflow-x-auto">
                                        <Table>
                                            <TableHeader>
                                                <TableRow className="border-b border-gray-100">
                                                    <TableCell
                                                        isHeader
                                                        className="py-2 text-left text-xs uppercase text-gray-500"
                                                    >
                                                        Penerima
                                                    </TableCell>
                                                    <TableCell
                                                        isHeader
                                                        className="py-2 text-left text-xs uppercase text-gray-500"
                                                    >
                                                        Status
                                                    </TableCell>
                                                    <TableCell
                                                        isHeader
                                                        className="py-2 text-left text-xs uppercase text-gray-500"
                                                    >
                                                        Dibaca pada
                                                    </TableCell>
                                                </TableRow>
                                            </TableHeader>
                                            <TableBody>
                                                {announcement.recipients.map((recipient) => (
                                                    <TableRow
                                                        key={recipient.id}
                                                        className="border-b border-gray-50 last:border-0"
                                                    >
                                                        <TableCell className="py-2 text-sm text-gray-700">
                                                            {recipient.name ?? '-'}
                                                        </TableCell>
                                                        <TableCell className="py-2">
                                                            <Badge
                                                                color={recipient.read ? 'success' : 'gray'}
                                                                variant="light"
                                                                size="sm"
                                                            >
                                                                {recipient.read ? 'Dibaca' : 'Belum'}
                                                            </Badge>
                                                        </TableCell>
                                                        <TableCell className="py-2 text-sm text-gray-500">
                                                            {dateLabel(recipient.readAt)}
                                                        </TableCell>
                                                    </TableRow>
                                                ))}
                                            </TableBody>
                                        </Table>
                                    </div>
                                </div>
                            )}
                        </CardContent>
                    </Card>
                </div>
            </div>

            <AnnouncementFormDialog open={dialogOpen} onOpenChange={setDialogOpen} members={members} />
        </SchoolAdminLayout>
    );
}
