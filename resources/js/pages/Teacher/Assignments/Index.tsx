import { Head, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { AssignmentFormDialog, GradeSubmissionDialog } from '@/components/school/teacher-assignment-dialogs';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { CheckCircleIcon, PlusIcon } from '@/icons';
import TeacherLayout from '@/layouts/teacher-layout';
import type { SharedProps } from '@/types/app';
import type { SubmissionRow, TeacherAssignmentRow } from '@/types/school';

interface TeacherAssignmentsProps extends SharedProps {
    assignments: TeacherAssignmentRow[];
    assignment?: TeacherAssignmentRow | null;
    submissions: SubmissionRow[];
    classes: { id: number; name: string }[];
    subjects: { id: number; name: string }[];
    filters: { assignmentId: number };
    stats: { assignments: number; pending: number; graded: number };
}

const statusBadge = (status: string) => {
    switch (status) {
        case 'published':
            return (
                <Badge color="success" variant="light" size="sm">
                    Terbit
                </Badge>
            );
        case 'closed':
            return (
                <Badge color="gray" variant="light" size="sm">
                    Ditutup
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

const submissionBadge = (status: string) => {
    switch (status) {
        case 'graded':
            return (
                <Badge color="success" variant="light" size="sm">
                    Dinilai
                </Badge>
            );
        case 'late':
            return (
                <Badge color="warning" variant="light" size="sm">
                    Terlambat
                </Badge>
            );
        default:
            return (
                <Badge color="info" variant="light" size="sm">
                    Dikumpulkan
                </Badge>
            );
    }
};

export default function TeacherAssignments() {
    const { props } = usePage<TeacherAssignmentsProps>();
    const { assignments, assignment, submissions, classes, subjects } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;
    const error = typeof props.error === 'string' ? props.error : null;
    const timezone = props.school?.timezone;

    const [createOpen, setCreateOpen] = useState(false);
    const [grading, setGrading] = useState<SubmissionRow | null>(null);

    const formatDate = (value: string) =>
        new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short', timeZone: timezone }).format(
            new Date(value),
        );

    const statCards = [
        { label: 'Tugas', value: props.stats.assignments },
        { label: 'Belum dinilai', value: props.stats.pending },
        { label: 'Sudah dinilai', value: props.stats.graded },
    ];

    return (
        <TeacherLayout>
            <Head title="Tugas" />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
                    <div>
                        <h2 className="text-2xl font-semibold text-gray-800">Tugas</h2>
                        <p className="mt-1 text-sm text-gray-500">Buat tugas, terbitkan, dan nilai submission siswa.</p>
                    </div>
                    <Button
                        onClick={() => setCreateOpen(true)}
                        disabled={classes.length === 0 || subjects.length === 0}
                    >
                        <PlusIcon className="size-4" />
                        Buat tugas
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
                    <Card className="h-fit">
                        <CardHeader>
                            <CardTitle>Tugas saya</CardTitle>
                            <CardDescription>{assignments.length} tugas</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-2">
                            {assignments.length === 0 ? (
                                <p className="text-sm text-gray-500">Belum ada tugas.</p>
                            ) : (
                                assignments.map((item) => (
                                    <button
                                        key={item.id}
                                        type="button"
                                        onClick={() =>
                                            router.get(
                                                '/teacher/assignments',
                                                { assignment_id: item.id },
                                                { preserveState: true, replace: true },
                                            )
                                        }
                                        className={`w-full rounded-lg border p-3 text-left transition-colors ${
                                            item.id === assignment?.id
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
                                        <p className="mt-1 text-xs text-gray-500">
                                            {item.class ?? '-'} · {item.subject ?? '-'}
                                        </p>
                                        <p className="text-xs text-gray-400">{formatDate(item.dueAt)}</p>
                                    </button>
                                ))
                            )}
                        </CardContent>
                    </Card>

                    <Card className="xl:col-span-2">
                        <CardHeader>
                            <CardTitle>Detail tugas</CardTitle>
                            <CardDescription>Submission dan penilaian</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {!assignment ? (
                                <p className="py-10 text-center text-sm text-gray-500">Pilih tugas dari daftar.</p>
                            ) : (
                                <div className="flex flex-col gap-4">
                                    <div className="flex flex-col justify-between gap-2 sm:flex-row sm:items-start">
                                        <div>
                                            <h3 className="text-lg font-semibold text-gray-800">{assignment.title}</h3>
                                            <p className="mt-1 text-xs text-gray-500">
                                                {assignment.class ?? '-'} · {assignment.subject ?? '-'} · due{' '}
                                                {formatDate(assignment.dueAt)} · maks {assignment.maxScore || '-'}
                                            </p>
                                        </div>
                                        <div className="flex items-center gap-2">
                                            {statusBadge(assignment.status)}
                                            {assignment.status === 'draft' && (
                                                <Button
                                                    size="sm"
                                                    onClick={() =>
                                                        router.post(
                                                            `/teacher/assignments/${assignment.id}/publish`,
                                                            {},
                                                            { preserveScroll: true },
                                                        )
                                                    }
                                                >
                                                    Terbitkan
                                                </Button>
                                            )}
                                        </div>
                                    </div>

                                    {assignment.instructions && (
                                        <p className="whitespace-pre-line rounded-lg bg-gray-50 p-4 text-sm text-gray-700">
                                            {assignment.instructions}
                                        </p>
                                    )}

                                    <div className="overflow-x-auto">
                                        <Table>
                                            <TableHeader>
                                                <TableRow className="border-b border-gray-100">
                                                    {['Siswa', 'Dikumpulkan', 'Status', 'Nilai', 'Aksi'].map(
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
                                                {submissions.length === 0 ? (
                                                    <TableRow>
                                                        <TableCell
                                                            className="py-6 text-center text-sm text-gray-500"
                                                            colSpan={5}
                                                        >
                                                            Belum ada submission.
                                                        </TableCell>
                                                    </TableRow>
                                                ) : (
                                                    submissions.map((submission) => (
                                                        <TableRow
                                                            key={submission.id}
                                                            className="border-b border-gray-50 last:border-0"
                                                        >
                                                            <TableCell className="py-2 text-sm font-medium text-gray-800">
                                                                {submission.student ?? '-'}
                                                            </TableCell>
                                                            <TableCell className="py-2 text-sm text-gray-500">
                                                                {formatDate(submission.submittedAt)}
                                                            </TableCell>
                                                            <TableCell className="py-2">
                                                                {submissionBadge(submission.status)}
                                                            </TableCell>
                                                            <TableCell className="py-2 text-sm text-gray-700">
                                                                {submission.score ?? '-'}
                                                            </TableCell>
                                                            <TableCell className="py-2">
                                                                <Button
                                                                    size="sm"
                                                                    variant="outline"
                                                                    onClick={() => setGrading(submission)}
                                                                >
                                                                    {submission.status === 'graded'
                                                                        ? 'Edit nilai'
                                                                        : 'Nilai'}
                                                                </Button>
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

            <AssignmentFormDialog
                open={createOpen}
                onOpenChange={setCreateOpen}
                classes={classes}
                subjects={subjects}
            />
            {assignment && (
                <GradeSubmissionDialog
                    open={grading !== null}
                    onOpenChange={(open) => !open && setGrading(null)}
                    assignmentId={assignment.id}
                    submission={grading}
                    maxScore={assignment.maxScore}
                />
            )}
        </TeacherLayout>
    );
}
