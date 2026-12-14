import { Head, router, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { ArrowLeftIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { ReportCardLineRow } from '@/types/school';

interface ReportCardShowProps extends SharedProps {
    card: { id: number; status: string; student: string; publishedAt: string; generatedAt: string };
    lines: ReportCardLineRow[];
}

const dateLabel = (value: string) =>
    value ? new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(value)) : '-';

export default function ReportCardShow() {
    const { props } = usePage<ReportCardShowProps>();
    const { card, lines } = props;

    return (
        <SchoolAdminLayout>
            <Head title={`Rapor ${card.student}`} />

            <div className="flex flex-col gap-6">
                <div className="flex items-center gap-3">
                    <Button
                        variant="outline"
                        size="icon"
                        onClick={() => router.visit('/school/report-cards')}
                        aria-label="Kembali"
                    >
                        <ArrowLeftIcon className="size-4" />
                    </Button>
                    <div>
                        <h2 className="text-2xl font-semibold text-gray-800">Rapor {card.student}</h2>
                        <p className="mt-1 text-sm text-gray-500">
                            Dibuat {dateLabel(card.generatedAt)} · diterbitkan {dateLabel(card.publishedAt)}
                        </p>
                    </div>
                    <Badge
                        color={card.status === 'published' ? 'success' : 'warning'}
                        variant="light"
                        size="sm"
                        className="ms-auto"
                    >
                        {card.status === 'published' ? 'Terbit' : 'Draft'}
                    </Badge>
                </div>

                <Card>
                    <CardHeader>
                        <CardTitle>Nilai per mapel</CardTitle>
                        <CardDescription>{lines.length} baris pada rapor ini</CardDescription>
                    </CardHeader>
                    <CardContent>
                        <div className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow className="border-b border-gray-100">
                                        {['Mapel', 'Nilai', 'Huruf', 'Kompetensi', 'Narasi'].map((label) => (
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
                                    {lines.length === 0 ? (
                                        <TableRow>
                                            <TableCell className="py-10 text-center text-sm text-gray-500" colSpan={5}>
                                                Rapor ini belum memiliki baris nilai.
                                            </TableCell>
                                        </TableRow>
                                    ) : (
                                        lines.map((line) => (
                                            <TableRow key={line.id} className="border-b border-gray-50 last:border-0">
                                                <TableCell className="py-3 text-sm font-medium text-gray-800">
                                                    {line.subject}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {line.numericScore ?? '-'}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {line.letterGrade ?? '-'}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {line.competency ?? '-'}
                                                </TableCell>
                                                <TableCell className="max-w-md py-3 text-sm text-gray-600">
                                                    {line.narrative ?? '-'}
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
        </SchoolAdminLayout>
    );
}
