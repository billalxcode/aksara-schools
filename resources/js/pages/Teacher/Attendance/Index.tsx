import { Head, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { CheckCircleIcon } from '@/icons';
import TeacherLayout from '@/layouts/teacher-layout';
import type { SharedProps } from '@/types/app';

interface TeacherAttendanceProps extends SharedProps {
    classes: { id: number; name: string }[];
    periods: { id: number; name: string }[];
    students: { id: number; name: string; nis: string; status?: string }[];
    summary: Record<string, number>;
    statuses: string[];
    filters: { classId: number; periodId: number; date: string };
}

const statusLabels: Record<string, string> = {
    present: 'Hadir',
    late: 'Terlambat',
    permission: 'Izin',
    sick: 'Sakit',
    absent: 'Alfa',
    excused: 'Dispensasi',
};

const statusColors: Record<string, 'success' | 'warning' | 'info' | 'error' | 'gray'> = {
    present: 'success',
    late: 'warning',
    permission: 'gray',
    sick: 'info',
    absent: 'error',
    excused: 'gray',
};

const selectClass =
    'h-10 rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

export default function TeacherAttendance() {
    const { props } = usePage<TeacherAttendanceProps>();
    const { classes, periods, students, statuses, filters } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;

    const [marks, setMarks] = useState<Record<string, string>>({});
    const [note, setNote] = useState('');

    useEffect(() => {
        setMarks(Object.fromEntries(students.map((student) => [String(student.id), student.status ?? 'present'])));
        setNote('');
    }, [students, filters.classId, filters.date, filters.periodId]);

    const visit = (overrides: { class_id?: string; period_id?: string; date?: string } = {}) =>
        router.get(
            '/teacher/attendance',
            {
                class_id: overrides.class_id ?? String(filters.classId ?? ''),
                period_id: overrides.period_id ?? String(filters.periodId ?? ''),
                date: overrides.date ?? filters.date,
            },
            { preserveState: true, replace: true },
        );

    const summary = statuses.map((status) => ({
        status,
        count: Object.values(marks).filter((value) => value === status).length,
    }));

    const save = () => {
        router.post(
            '/teacher/attendance',
            {
                class_id: filters.classId,
                period_id: filters.periodId === 0 ? null : filters.periodId,
                date: filters.date,
                note,
                statuses: marks,
            },
            { preserveScroll: true },
        );
    };

    return (
        <TeacherLayout>
            <Head title="Absensi" />

            <div className="flex flex-col gap-6">
                <div>
                    <h2 className="text-2xl font-semibold text-gray-800">Absensi</h2>
                    <p className="mt-1 text-sm text-gray-500">
                        Isi kehadiran siswa per kelas, tanggal, dan jam pelajaran.
                    </p>
                </div>

                {flashStatus && (
                    <Alert variant="success">
                        <CheckCircleIcon />
                        <AlertTitle>Berhasil</AlertTitle>
                        <AlertDescription>{flashStatus}</AlertDescription>
                    </Alert>
                )}

                <Card>
                    <CardHeader>
                        <CardTitle>Filter</CardTitle>
                        <CardDescription>Pilih kelas dan tanggal yang ingin diisi.</CardDescription>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-2 sm:flex-row">
                        <select
                            className={selectClass}
                            value={filters.classId}
                            onChange={(event) => visit({ class_id: event.target.value })}
                            aria-label="Kelas"
                        >
                            <option value={0}>Pilih kelas</option>
                            {classes.map((option) => (
                                <option key={option.id} value={option.id}>
                                    {option.name}
                                </option>
                            ))}
                        </select>
                        <Input
                            type="date"
                            value={filters.date}
                            onChange={(event) => visit({ date: event.target.value })}
                            aria-label="Tanggal"
                        />
                        <select
                            className={selectClass}
                            value={filters.periodId}
                            onChange={(event) => visit({ period_id: event.target.value })}
                            aria-label="Jam pelajaran"
                        >
                            <option value={0}>Harian (tanpa jam)</option>
                            {periods.map((option) => (
                                <option key={option.id} value={option.id}>
                                    {option.name}
                                </option>
                            ))}
                        </select>
                    </CardContent>
                </Card>

                <div className="grid gap-4 xl:grid-cols-3">
                    <Card className="xl:col-span-2">
                        <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                            <div>
                                <CardTitle>Checklist siswa</CardTitle>
                                <CardDescription>{students.length} siswa</CardDescription>
                            </div>
                            <Button
                                variant="outline"
                                size="sm"
                                disabled={students.length === 0}
                                onClick={() =>
                                    setMarks(
                                        Object.fromEntries(students.map((student) => [String(student.id), 'present'])),
                                    )
                                }
                            >
                                Tandai semua hadir
                            </Button>
                        </CardHeader>
                        <CardContent>
                            {filters.classId === 0 ? (
                                <p className="py-8 text-center text-sm text-gray-500">Pilih kelas terlebih dahulu.</p>
                            ) : (
                                <div className="overflow-x-auto">
                                    <Table>
                                        <TableHeader>
                                            <TableRow className="border-b border-gray-100">
                                                {['NIS', 'Nama', 'Status'].map((label) => (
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
                                            {students.map((student) => (
                                                <TableRow
                                                    key={student.id}
                                                    className="border-b border-gray-50 last:border-0"
                                                >
                                                    <TableCell className="py-2 text-sm text-gray-600">
                                                        {student.nis}
                                                    </TableCell>
                                                    <TableCell className="py-2 text-sm font-medium text-gray-800">
                                                        {student.name}
                                                    </TableCell>
                                                    <TableCell className="py-2">
                                                        <select
                                                            className={selectClass}
                                                            value={marks[String(student.id)] ?? 'present'}
                                                            onChange={(event) =>
                                                                setMarks((current) => ({
                                                                    ...current,
                                                                    [String(student.id)]: event.target.value,
                                                                }))
                                                            }
                                                            aria-label={`Status ${student.name}`}
                                                        >
                                                            {statuses.map((status) => (
                                                                <option key={status} value={status}>
                                                                    {statusLabels[status] ?? status}
                                                                </option>
                                                            ))}
                                                        </select>
                                                    </TableCell>
                                                </TableRow>
                                            ))}
                                        </TableBody>
                                    </Table>
                                </div>
                            )}

                            <div className="mt-4 space-y-1.5">
                                <label htmlFor="attendance-note" className="text-sm font-medium text-gray-700">
                                    Catatan (opsional)
                                </label>
                                <Input
                                    id="attendance-note"
                                    value={note}
                                    onChange={(event) => setNote(event.target.value)}
                                    placeholder="Catatan untuk seluruh kelas"
                                />
                            </div>

                            <div className="mt-4 flex justify-end">
                                <Button onClick={save} disabled={filters.classId === 0 || students.length === 0}>
                                    Simpan absensi
                                </Button>
                            </div>
                        </CardContent>
                    </Card>

                    <Card className="h-fit">
                        <CardHeader>
                            <CardTitle>Ringkasan</CardTitle>
                            <CardDescription>Berdasarkan pilihan saat ini</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-2">
                            {summary.map((row) => (
                                <div key={row.status} className="flex items-center justify-between gap-2">
                                    <Badge color={statusColors[row.status] ?? 'gray'} variant="light" size="sm">
                                        {statusLabels[row.status] ?? row.status}
                                    </Badge>
                                    <span className="text-sm font-medium text-gray-800">{row.count}</span>
                                </div>
                            ))}
                        </CardContent>
                    </Card>
                </div>
            </div>
        </TeacherLayout>
    );
}
