import { Head, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { PeopleTabs } from '@/components/school/people-tabs';
import { StaffFormDialog } from '@/components/school/staff-form-dialog';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { ArchiveIcon, CheckCircleIcon, PencilIcon, PlusIcon, UsersIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { ClassOption, StaffRow } from '@/types/school';
import { employmentStatusColor, employmentStatusLabel, employmentTypeLabel } from '@/utils/employment';

interface StaffIndexProps extends SharedProps {
    staff: StaffRow[];
    departments: ClassOption[];
    employmentTypes: string[];
    filters: { search: string; status: string; departmentId: number };
    pagination: { page: number; perPage: number; total: number; lastPage: number };
    stats: { active: number; onLeave: number; archived: number };
}

const selectClass =
    'h-10 rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

export default function StaffIndex() {
    const { props } = usePage<StaffIndexProps>();
    const { staff, departments, employmentTypes, filters, pagination, stats } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;
    const error = typeof props.error === 'string' ? props.error : null;

    const [search, setSearch] = useState(filters.search ?? '');
    const [status, setStatus] = useState(filters.status ?? '');
    const [departmentID, setDepartmentID] = useState(filters.departmentId ? String(filters.departmentId) : '');
    const [createOpen, setCreateOpen] = useState(false);
    const [editing, setEditing] = useState<StaffRow | null>(null);

    const visit = (page: number, overrides: { search?: string; status?: string; department_id?: string } = {}) => {
        router.get(
            '/school/staff',
            {
                search: overrides.search ?? search,
                status: overrides.status ?? status,
                department_id: overrides.department_id ?? departmentID,
                page,
            },
            { preserveState: true, replace: true },
        );
    };

    const departmentName = (id: number | null) => departments.find((option) => option.id === id)?.name ?? '-';

    return (
        <SchoolAdminLayout>
            <Head title="Guru & Staff" />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
                    <div>
                        <h2 className="text-2xl font-semibold text-gray-800">Guru & Staff</h2>
                        <p className="mt-1 text-sm text-gray-500">Kelola data guru dan tenaga kependidikan.</p>
                    </div>
                    <Button onClick={() => setCreateOpen(true)}>
                        <PlusIcon className="size-4" />
                        Tambah staff
                    </Button>
                </div>

                <PeopleTabs active="staff" />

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
                    {[
                        { label: 'Staff aktif', value: stats.active },
                        { label: 'Sedang cuti', value: stats.onLeave },
                        { label: 'Diarsipkan', value: stats.archived },
                    ].map((card) => (
                        <Card key={card.label}>
                            <CardContent className="flex items-center justify-between gap-3 p-5">
                                <div>
                                    <p className="text-sm text-gray-500">{card.label}</p>
                                    <p className="mt-1 text-2xl font-semibold text-gray-800">{card.value}</p>
                                </div>
                                <span className="flex size-10 items-center justify-center rounded-lg bg-brand-50 text-brand-500">
                                    <UsersIcon className="size-5" />
                                </span>
                            </CardContent>
                        </Card>
                    ))}
                </div>

                <Card>
                    <CardHeader>
                        <CardTitle>Daftar staff</CardTitle>
                        <CardDescription>{pagination.total} staff ditemukan</CardDescription>
                    </CardHeader>
                    <CardContent>
                        <form
                            className="mb-4 flex flex-col gap-2 sm:flex-row"
                            onSubmit={(event) => {
                                event.preventDefault();
                                visit(1);
                            }}
                        >
                            <Input
                                placeholder="Cari nama atau NIP..."
                                value={search}
                                onChange={(event) => setSearch(event.target.value)}
                                className="sm:flex-1"
                            />
                            <select
                                className={selectClass}
                                value={status}
                                onChange={(event) => {
                                    setStatus(event.target.value);
                                    visit(1, { status: event.target.value });
                                }}
                                aria-label="Filter status"
                            >
                                <option value="">Semua status</option>
                                <option value="active">Aktif</option>
                                <option value="on_leave">Cuti</option>
                                <option value="inactive">Nonaktif</option>
                                <option value="archived">Arsip</option>
                            </select>
                            <select
                                className={selectClass}
                                value={departmentID}
                                onChange={(event) => {
                                    setDepartmentID(event.target.value);
                                    visit(1, { department_id: event.target.value });
                                }}
                                aria-label="Filter departemen"
                            >
                                <option value="">Semua departemen</option>
                                {departments.map((option) => (
                                    <option key={option.id} value={option.id}>
                                        {option.name}
                                    </option>
                                ))}
                            </select>
                            <Button type="submit" variant="outline">
                                Cari
                            </Button>
                        </form>

                        <div className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow className="border-b border-gray-100">
                                        {['NIP', 'Nama', 'Jabatan', 'Departemen', 'Status', 'Aksi'].map((label) => (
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
                                    {staff.length === 0 ? (
                                        <TableRow>
                                            <TableCell className="py-10 text-center text-sm text-gray-500" colSpan={6}>
                                                Belum ada staff yang cocok.
                                            </TableCell>
                                        </TableRow>
                                    ) : (
                                        staff.map((member) => (
                                            <TableRow key={member.id} className="border-b border-gray-50 last:border-0">
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {member.employee_number}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm font-medium text-gray-800">
                                                    {member.name}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {member.position}
                                                </TableCell>
                                                <TableCell className="py-3 text-sm text-gray-600">
                                                    {departmentName(member.department_id)}
                                                </TableCell>
                                                <TableCell className="py-3">
                                                    <Badge
                                                        color={employmentStatusColor(member.employment_status)}
                                                        variant="light"
                                                        size="sm"
                                                    >
                                                        {employmentStatusLabel(member.employment_status)}
                                                    </Badge>
                                                </TableCell>
                                                <TableCell className="py-3">
                                                    <div className="flex gap-1">
                                                        <Button
                                                            variant="ghost"
                                                            size="icon"
                                                            aria-label="Edit"
                                                            onClick={() => setEditing(member)}
                                                        >
                                                            <PencilIcon className="size-4" />
                                                        </Button>
                                                        <Button
                                                            variant="ghost"
                                                            size="icon"
                                                            aria-label="Arsipkan"
                                                            disabled={member.employment_status === 'archived'}
                                                            onClick={() =>
                                                                router.post(
                                                                    `/school/staff/${member.id}/archive`,
                                                                    {},
                                                                    { preserveScroll: true },
                                                                )
                                                            }
                                                        >
                                                            <ArchiveIcon className="size-4" />
                                                        </Button>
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

            <StaffFormDialog
                open={createOpen}
                onOpenChange={setCreateOpen}
                employmentTypes={employmentTypes}
                departments={departments}
            />
            <StaffFormDialog
                key={editing?.id ?? 'none'}
                open={editing !== null}
                onOpenChange={(open) => !open && setEditing(null)}
                employmentTypes={employmentTypes}
                departments={departments}
                staff={editing}
            />
        </SchoolAdminLayout>
    );
}
