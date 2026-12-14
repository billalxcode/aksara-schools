import { Head, Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { ClassFormDialog } from '@/components/school/class-form-dialog';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { CheckCircleIcon, LayerIcon, PlusIcon, UserCircleIcon, UsersIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { AcademicYearOption, ClassRow, GradeOption, TrackOption } from '@/types/school';

interface ClassesIndexProps extends SharedProps {
    classes: ClassRow[];
    years: AcademicYearOption[];
    grades: GradeOption[];
    tracks: TrackOption[];
    filters: { academicYearId: number; gradeLevelId: number; search: string };
    stats: { classes: number; capacity: number; students: number; fillPercentage: number };
}

const selectClass =
    'h-10 rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

export default function ClassesIndex() {
    const { props } = usePage<ClassesIndexProps>();
    const { classes, years, grades, tracks, filters, stats } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;

    const [search, setSearch] = useState(filters.search ?? '');
    const [dialogOpen, setDialogOpen] = useState(false);

    const visit = (overrides: { academic_year_id?: string; grade_level_id?: string; search?: string } = {}) => {
        router.get(
            '/school/classes',
            {
                academic_year_id: overrides.academic_year_id ?? String(filters.academicYearId ?? ''),
                grade_level_id: overrides.grade_level_id ?? String(filters.gradeLevelId ?? ''),
                search: overrides.search ?? search,
            },
            { preserveState: true, replace: true },
        );
    };

    const statCards = [
        { label: 'Kelas', value: stats.classes, icon: LayerIcon },
        { label: 'Siswa terdaftar', value: stats.students, icon: UserCircleIcon },
        { label: 'Total kapasitas', value: stats.capacity, icon: UsersIcon },
        { label: 'Keterisian', value: `${stats.fillPercentage}%`, icon: CheckCircleIcon },
    ];

    return (
        <SchoolAdminLayout>
            <Head title="Kelas & Mapel" />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
                    <div>
                        <h2 className="text-2xl font-semibold text-gray-800">Kelas & Mapel</h2>
                        <p className="mt-1 text-sm text-gray-500">
                            Daftar kelas per tahun ajaran beserta siswa dan jadwalnya.
                        </p>
                    </div>
                    <Button onClick={() => setDialogOpen(true)} disabled={years.length === 0 || grades.length === 0}>
                        <PlusIcon className="size-4" />
                        Tambah kelas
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
                        <CardTitle>Filter</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <form
                            className="flex flex-col gap-2 sm:flex-row"
                            onSubmit={(event) => {
                                event.preventDefault();
                                visit();
                            }}
                        >
                            <select
                                className={selectClass}
                                value={filters.academicYearId}
                                onChange={(event) => visit({ academic_year_id: event.target.value })}
                                aria-label="Filter tahun ajaran"
                            >
                                {years.map((year) => (
                                    <option key={year.id} value={year.id}>
                                        {year.label}
                                    </option>
                                ))}
                            </select>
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
                            <Input
                                placeholder="Cari nama atau kode kelas..."
                                value={search}
                                onChange={(event) => setSearch(event.target.value)}
                                className="sm:flex-1"
                            />
                            <Button type="submit" variant="outline">
                                Cari
                            </Button>
                        </form>
                    </CardContent>
                </Card>

                {classes.length === 0 ? (
                    <Card>
                        <CardContent className="py-12 text-center">
                            <p className="text-sm text-gray-500">Belum ada kelas pada filter ini.</p>
                            <Button
                                className="mt-4"
                                onClick={() => setDialogOpen(true)}
                                disabled={years.length === 0 || grades.length === 0}
                            >
                                <PlusIcon className="size-4" />
                                Tambah kelas pertama
                            </Button>
                        </CardContent>
                    </Card>
                ) : (
                    <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
                        {classes.map((row) => {
                            const percent = row.capacity > 0 ? Math.min((row.students / row.capacity) * 100, 100) : 0;

                            return (
                                <Card key={row.id} className="flex flex-col">
                                    <CardHeader className="gap-2">
                                        <div className="flex items-start justify-between gap-2">
                                            <CardTitle className="text-lg">{row.displayName}</CardTitle>
                                            <Badge color="gray" variant="light" size="sm">
                                                {row.year}
                                            </Badge>
                                        </div>
                                        <CardDescription className="flex flex-wrap items-center gap-1">
                                            <Badge color="primary" variant="light" size="sm">
                                                {row.grade}
                                            </Badge>
                                            {row.track && (
                                                <Badge color="info" variant="light" size="sm">
                                                    {row.track}
                                                </Badge>
                                            )}
                                            <span className="text-xs text-gray-400">Kode {row.code}</span>
                                        </CardDescription>
                                    </CardHeader>
                                    <CardContent className="flex flex-1 flex-col justify-between gap-4">
                                        <div>
                                            <div className="mb-1 flex items-center justify-between text-sm">
                                                <span className="text-gray-500">Siswa</span>
                                                <span className="font-medium text-gray-800">
                                                    {row.students}/{row.capacity}
                                                </span>
                                            </div>
                                            <div className="h-2 overflow-hidden rounded-full bg-gray-100">
                                                <div
                                                    className="h-full rounded-full bg-brand-500"
                                                    style={{ width: `${percent}%` }}
                                                />
                                            </div>
                                        </div>

                                        <Link
                                            href={`/school/classes/${row.id}`}
                                            className="inline-flex h-9 items-center justify-center rounded-lg border border-gray-300 text-sm font-medium text-gray-700 hover:bg-gray-50"
                                        >
                                            Buka kelas
                                        </Link>
                                    </CardContent>
                                </Card>
                            );
                        })}
                    </div>
                )}
            </div>

            <ClassFormDialog
                open={dialogOpen}
                onOpenChange={setDialogOpen}
                years={years}
                grades={grades}
                tracks={tracks}
                defaultYearId={filters.academicYearId}
            />
        </SchoolAdminLayout>
    );
}
