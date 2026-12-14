import { Head, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { SubjectFormDialog } from '@/components/school/subject-form-dialog';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { CheckCircleIcon, LayerIcon, PlusIcon, TaskIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { DepartmentOption, GradeOption, SubjectRow, TrackOption } from '@/types/school';
import { subjectTypeColor, subjectTypeLabel } from '@/utils/subject';

interface SubjectsIndexProps extends SharedProps {
    subjects: SubjectRow[];
    grades: GradeOption[];
    tracks: TrackOption[];
    departments: DepartmentOption[];
    typeOptions: string[];
    filters: { gradeLevelId: number; type: string; search: string };
    stats: { total: number; byType: Record<string, number> };
}

const selectClass =
    'h-10 rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

export default function SubjectsIndex() {
    const { props } = usePage<SubjectsIndexProps>();
    const { subjects, grades, tracks, departments, typeOptions, filters, stats } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;

    const [search, setSearch] = useState(filters.search ?? '');
    const [dialogOpen, setDialogOpen] = useState(false);

    const visit = (overrides: { grade_level_id?: string; type?: string; search?: string } = {}) => {
        router.get(
            '/school/subjects',
            {
                grade_level_id: overrides.grade_level_id ?? String(filters.gradeLevelId ?? ''),
                type: overrides.type ?? filters.type ?? '',
                search: overrides.search ?? search,
            },
            { preserveState: true, replace: true },
        );
    };

    const others = stats.total - (stats.byType.core ?? 0) - (stats.byType.elective ?? 0);
    const statCards = [
        { label: 'Total mapel', value: stats.total, icon: LayerIcon },
        { label: 'Mapel inti', value: stats.byType.core ?? 0, icon: TaskIcon },
        { label: 'Mapel pilihan', value: stats.byType.elective ?? 0, icon: TaskIcon },
        { label: 'Lainnya', value: others, icon: TaskIcon },
    ];

    return (
        <SchoolAdminLayout>
            <Head title="Kelas & Mapel" />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
                    <div>
                        <h2 className="text-2xl font-semibold text-gray-800">Mata Pelajaran</h2>
                        <p className="mt-1 text-sm text-gray-500">Mapel, jenjang pemakai, dan kebutuhan jadwalnya.</p>
                    </div>
                    <Button onClick={() => setDialogOpen(true)} disabled={grades.length === 0}>
                        <PlusIcon className="size-4" />
                        Tambah mapel
                    </Button>
                </div>

                {flashStatus && (
                    <Alert variant="success">
                        <CheckCircleIcon />
                        <AlertTitle>Berhasil</AlertTitle>
                        <AlertDescription>{flashStatus}</AlertDescription>
                    </Alert>
                )}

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

                <Card>
                    <CardHeader>
                        <CardTitle>Daftar mapel</CardTitle>
                        <CardDescription>{subjects.length} mapel pada filter ini</CardDescription>
                    </CardHeader>
                    <CardContent>
                        <form
                            className="mb-4 flex flex-col gap-2 sm:flex-row"
                            onSubmit={(event) => {
                                event.preventDefault();
                                visit();
                            }}
                        >
                            <select
                                className={selectClass}
                                value={filters.gradeLevelId ?? 0}
                                onChange={(event) => visit({ grade_level_id: event.target.value })}
                                aria-label="Filter jenjang"
                            >
                                <option value={0}>Semua jenjang</option>
                                {grades.map((grade) => (
                                    <option key={grade.id} value={grade.id}>
                                        {grade.name}
                                    </option>
                                ))}
                            </select>
                            <select
                                className={selectClass}
                                value={filters.type ?? ''}
                                onChange={(event) => visit({ type: event.target.value })}
                                aria-label="Filter tipe"
                            >
                                <option value="">Semua tipe</option>
                                {typeOptions.map((type) => (
                                    <option key={type} value={type}>
                                        {subjectTypeLabel(type)}
                                    </option>
                                ))}
                            </select>
                            <Input
                                placeholder="Cari nama atau kode mapel..."
                                value={search}
                                onChange={(event) => setSearch(event.target.value)}
                                className="sm:flex-1"
                            />
                            <Button type="submit" variant="outline">
                                Cari
                            </Button>
                        </form>

                        <div className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow className="border-b border-gray-100">
                                        {[
                                            'Kode',
                                            'Nama',
                                            'Tipe',
                                            'Jam/minggu',
                                            'Kebutuhan',
                                            'Jenjang',
                                            'Departemen',
                                        ].map((label) => (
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
                                    {subjects.length === 0 ? (
                                        <TableRow>
                                            <TableCell className="py-10 text-center text-sm text-gray-500" colSpan={7}>
                                                Belum ada mapel yang cocok.
                                            </TableCell>
                                        </TableRow>
                                    ) : (
                                        subjects.map((subject) => (
                                            <TableRow
                                                key={subject.id}
                                                className="border-b border-gray-50 last:border-0"
                                            >
                                                <TableCell className="py-3 text-sm font-medium text-gray-800">
                                                    {subject.code}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-700">
                                                    {subject.name}
                                                </TableCell>
                                                <TableCell className="py-3">
                                                    <Badge
                                                        color={subjectTypeColor(subject.type)}
                                                        variant="light"
                                                        size="sm"
                                                    >
                                                        {subjectTypeLabel(subject.type)}
                                                    </Badge>
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {subject.weeklyPeriods}
                                                </TableCell>
                                                <TableCell className="py-3">
                                                    <div className="flex flex-wrap gap-1">
                                                        {subject.requiresLab && (
                                                            <Badge color="info" variant="light" size="sm">
                                                                Lab
                                                            </Badge>
                                                        )}
                                                        {subject.requiresDoublePeriod && (
                                                            <Badge color="warning" variant="light" size="sm">
                                                                2 jam
                                                            </Badge>
                                                        )}
                                                        {!subject.requiresLab && !subject.requiresDoublePeriod && (
                                                            <span className="text-sm text-gray-400">-</span>
                                                        )}
                                                    </div>
                                                </TableCell>
                                                <TableCell className="py-3">
                                                    <div className="flex flex-wrap gap-1">
                                                        {subject.grades.length === 0 ? (
                                                            <span className="text-sm text-gray-400">-</span>
                                                        ) : (
                                                            subject.grades.map((grade) => (
                                                                <Badge
                                                                    key={grade.id}
                                                                    color="gray"
                                                                    variant="light"
                                                                    size="sm"
                                                                >
                                                                    {grade.name}
                                                                </Badge>
                                                            ))
                                                        )}
                                                    </div>
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {subject.department || '-'}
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

            <SubjectFormDialog
                open={dialogOpen}
                onOpenChange={setDialogOpen}
                grades={grades}
                tracks={tracks}
                departments={departments}
                typeOptions={typeOptions}
            />
        </SchoolAdminLayout>
    );
}
