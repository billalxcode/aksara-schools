import { Head, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { AssessmentFormDialog } from '@/components/school/assessment-form-dialog';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { CheckCircleIcon, PlusIcon, TaskIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type {
    AssessmentRosterRow,
    AssessmentRow,
    CategoryOption,
    PersonOption,
    SubjectOption,
    TermOption,
} from '@/types/school';

interface AssessmentsIndexProps extends SharedProps {
    classes: PersonOption[];
    terms: TermOption[];
    subjects: SubjectOption[];
    teachers: PersonOption[];
    categories: CategoryOption[];
    assessments: AssessmentRow[];
    roster: AssessmentRosterRow[];
    filters: { classId: number; termId: number; assessmentId: number };
    stats: { assessments: number; average: string; graded: number; maxScore: string; title?: string; status?: string };
}

const selectClass =
    'h-10 rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

const typeLabel = (value: string) =>
    ({
        formative: 'Formatif',
        summative: 'Sumatif',
        quiz: 'Kuis',
        midterm: 'UTS',
        final: 'UAS',
        practical: 'Praktik',
        project: 'Proyek',
        remedial: 'Remedial',
        makeup: 'Susulan',
        custom: 'Kustom',
    })[value] ?? value;

export default function AssessmentsIndex() {
    const { props } = usePage<AssessmentsIndexProps>();
    const { classes, terms, subjects, teachers, categories, assessments, roster, filters, stats } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;
    const error = typeof props.error === 'string' ? props.error : null;

    const [dialogOpen, setDialogOpen] = useState(false);
    const [scores, setScores] = useState<Record<string, string>>({});

    useEffect(() => {
        setScores(Object.fromEntries(roster.map((student) => [String(student.id), student.score ?? ''])));
    }, [roster]);

    const visit = (overrides: { class_id?: string; term_id?: string; assessment_id?: string } = {}) => {
        router.get(
            '/school/assessments',
            {
                class_id: overrides.class_id ?? String(filters.classId ?? ''),
                term_id: overrides.term_id ?? String(filters.termId ?? ''),
                assessment_id: overrides.assessment_id ?? String(filters.assessmentId ?? ''),
            },
            { preserveState: true, replace: true },
        );
    };

    const saveScores = () => {
        router.post(`/school/assessments/${filters.assessmentId}/scores`, { scores }, { preserveScroll: true });
    };

    const statCards = [
        { label: 'Asesmen', value: String(stats.assessments) },
        { label: 'Rata-rata', value: stats.average },
        { label: 'Sudah dinilai', value: String(stats.graded) },
        { label: 'Skor maksimum', value: stats.maxScore },
    ];

    return (
        <SchoolAdminLayout>
            <Head title="Akademik" />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
                    <div>
                        <h2 className="text-2xl font-semibold text-gray-800">Asesmen & Nilai</h2>
                        <p className="mt-1 text-sm text-gray-500">
                            Input nilai per asesmen dan pantau kelengkapan penilaian kelas.
                        </p>
                    </div>
                    <Button
                        onClick={() => setDialogOpen(true)}
                        disabled={classes.length === 0 || subjects.length === 0 || teachers.length === 0}
                    >
                        <PlusIcon className="size-4" />
                        Tambah asesmen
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
                        value={filters.termId}
                        onChange={(event) => visit({ term_id: event.target.value })}
                        aria-label="Filter semester"
                    >
                        <option value={0}>Semua semester</option>
                        {terms.map((option) => (
                            <option key={option.id} value={option.id}>
                                {option.name} ({option.sequence})
                            </option>
                        ))}
                    </select>
                </div>

                <div className="grid gap-4 xl:grid-cols-3">
                    <Card>
                        <CardHeader>
                            <CardTitle>Daftar asesmen</CardTitle>
                            <CardDescription>{assessments.length} asesmen pada filter ini</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-2">
                            {assessments.length === 0 ? (
                                <p className="text-sm text-gray-500">Belum ada asesmen untuk kelas ini.</p>
                            ) : (
                                assessments.map((assessment) => (
                                    <button
                                        key={assessment.id}
                                        type="button"
                                        onClick={() => visit({ assessment_id: String(assessment.id) })}
                                        className={`w-full rounded-lg border p-3 text-left transition-colors ${
                                            assessment.id === filters.assessmentId
                                                ? 'border-brand-300 bg-brand-50'
                                                : 'border-gray-100 hover:bg-gray-50'
                                        }`}
                                    >
                                        <div className="flex items-start justify-between gap-2">
                                            <p className="text-sm font-medium text-gray-800">{assessment.title}</p>
                                            <Badge
                                                color={assessment.status === 'published' ? 'success' : 'gray'}
                                                variant="light"
                                                size="sm"
                                            >
                                                {assessment.status === 'published' ? 'Terbit' : 'Draft'}
                                            </Badge>
                                        </div>
                                        <p className="mt-1 text-xs text-gray-500">
                                            {assessment.subject ?? '-'} · {typeLabel(assessment.type)} · maks{' '}
                                            {assessment.maxScore}
                                        </p>
                                    </button>
                                ))
                            )}
                        </CardContent>
                    </Card>

                    <Card className="xl:col-span-2">
                        <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                            <div>
                                <CardTitle>{stats.title ?? 'Pilih asesmen'}</CardTitle>
                                <CardDescription>{roster.length} siswa pada kelas ini</CardDescription>
                            </div>
                            {filters.assessmentId !== 0 && stats.status === 'draft' && (
                                <Button
                                    variant="outline"
                                    size="sm"
                                    onClick={() =>
                                        router.post(
                                            `/school/assessments/${filters.assessmentId}/publish`,
                                            {},
                                            { preserveScroll: true },
                                        )
                                    }
                                >
                                    Terbitkan
                                </Button>
                            )}
                        </CardHeader>
                        <CardContent>
                            {filters.assessmentId === 0 ? (
                                <p className="py-8 text-center text-sm text-gray-500">
                                    Belum ada asesmen yang dipilih.
                                </p>
                            ) : roster.length === 0 ? (
                                <p className="py-8 text-center text-sm text-gray-500">
                                    Belum ada siswa aktif di kelas ini.
                                </p>
                            ) : (
                                <>
                                    <div className="overflow-x-auto">
                                        <table className="min-w-full">
                                            <thead>
                                                <tr className="border-b border-gray-100">
                                                    <th className="py-2 pr-3 text-left text-xs font-medium uppercase text-gray-500">
                                                        NIS
                                                    </th>
                                                    <th className="py-2 pr-3 text-left text-xs font-medium uppercase text-gray-500">
                                                        Nama
                                                    </th>
                                                    <th className="w-32 py-2 text-left text-xs font-medium uppercase text-gray-500">
                                                        Nilai
                                                    </th>
                                                </tr>
                                            </thead>
                                            <tbody>
                                                {roster.map((student) => (
                                                    <tr
                                                        key={student.id}
                                                        className="border-b border-gray-50 last:border-0"
                                                    >
                                                        <td className="py-2 pr-3 text-sm text-gray-600">
                                                            {student.nis}
                                                        </td>
                                                        <td className="py-2 pr-3 text-sm text-gray-800">
                                                            {student.name}
                                                        </td>
                                                        <td className="py-2">
                                                            <Input
                                                                type="number"
                                                                min={0}
                                                                max={Number(stats.maxScore)}
                                                                step="0.01"
                                                                value={scores[String(student.id)] ?? ''}
                                                                onChange={(event) =>
                                                                    setScores((current) => ({
                                                                        ...current,
                                                                        [String(student.id)]: event.target.value,
                                                                    }))
                                                                }
                                                                aria-label={`Nilai ${student.name}`}
                                                            />
                                                        </td>
                                                    </tr>
                                                ))}
                                            </tbody>
                                        </table>
                                    </div>
                                    <div className="mt-4 flex justify-end">
                                        <Button onClick={saveScores}>
                                            <TaskIcon className="size-4" />
                                            Simpan nilai
                                        </Button>
                                    </div>
                                </>
                            )}
                        </CardContent>
                    </Card>
                </div>
            </div>

            <AssessmentFormDialog
                open={dialogOpen}
                onOpenChange={setDialogOpen}
                classes={classes}
                subjects={subjects}
                teachers={teachers}
                terms={terms}
                categories={categories}
                defaultClassId={filters.classId}
            />
        </SchoolAdminLayout>
    );
}
