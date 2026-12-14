import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import { selectClass } from '@/components/school/teacher-form-dialog';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import type { ClassOption, StaffRow } from '@/types/school';
import { employmentTypeLabel } from '@/utils/employment';

interface Props {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    employmentTypes: string[];
    departments: ClassOption[];
    staff?: StaffRow | null;
}

export function StaffFormDialog({ open, onOpenChange, employmentTypes, departments, staff }: Props) {
    const editing = Boolean(staff);

    const form = useForm({
        name: staff?.name ?? '',
        employee_number: staff?.employee_number ?? '',
        gender: staff?.gender ?? 'female',
        email: staff?.email ?? '',
        phone: staff?.phone ?? '',
        position: staff?.position ?? '',
        department_id: staff?.department_id ? String(staff.department_id) : '',
        employment_type: staff?.employment_type ?? 'permanent',
    });

    const submit = (event: FormEvent) => {
        event.preventDefault();

        const options = { preserveScroll: true, onSuccess: () => onOpenChange(false) };
        if (staff) {
            form.put(`/school/staff/${staff.id}`, options);

            return;
        }

        form.post('/school/staff', options);
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-w-lg">
                <DialogHeader>
                    <DialogTitle>{editing ? 'Edit staff' : 'Tambah staff'}</DialogTitle>
                    <DialogDescription>Identitas, jabatan, dan departemen staff.</DialogDescription>
                </DialogHeader>

                <form onSubmit={submit} className="space-y-4">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div className="space-y-1.5 sm:col-span-2">
                            <Label htmlFor="staff-name">Nama lengkap</Label>
                            <Input
                                id="staff-name"
                                value={form.data.name}
                                onChange={(event) => form.setData('name', event.target.value)}
                            />
                            {form.errors.name && <p className="text-sm text-red-500">{form.errors.name}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="staff-nip">NIP</Label>
                            <Input
                                id="staff-nip"
                                value={form.data.employee_number}
                                onChange={(event) => form.setData('employee_number', event.target.value)}
                            />
                            {form.errors.employee_number && (
                                <p className="text-sm text-red-500">{form.errors.employee_number}</p>
                            )}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="staff-gender">Jenis kelamin</Label>
                            <select
                                id="staff-gender"
                                className={selectClass}
                                value={form.data.gender}
                                onChange={(event) => form.setData('gender', event.target.value as 'male' | 'female')}
                            >
                                <option value="female">Perempuan</option>
                                <option value="male">Laki-laki</option>
                            </select>
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="staff-position">Jabatan</Label>
                            <Input
                                id="staff-position"
                                value={form.data.position}
                                onChange={(event) => form.setData('position', event.target.value)}
                            />
                            {form.errors.position && <p className="text-sm text-red-500">{form.errors.position}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="staff-department">Departemen</Label>
                            <select
                                id="staff-department"
                                className={selectClass}
                                value={form.data.department_id}
                                onChange={(event) => form.setData('department_id', event.target.value)}
                            >
                                <option value="">Tanpa departemen</option>
                                {departments.map((option) => (
                                    <option key={option.id} value={option.id}>
                                        {option.name}
                                    </option>
                                ))}
                            </select>
                            {form.errors.department_id && (
                                <p className="text-sm text-red-500">{form.errors.department_id}</p>
                            )}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="staff-employment">Kepegawaian</Label>
                            <select
                                id="staff-employment"
                                className={selectClass}
                                value={form.data.employment_type}
                                onChange={(event) => form.setData('employment_type', event.target.value)}
                            >
                                {employmentTypes.map((type) => (
                                    <option key={type} value={type}>
                                        {employmentTypeLabel(type)}
                                    </option>
                                ))}
                            </select>
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="staff-email">Email</Label>
                            <Input
                                id="staff-email"
                                type="email"
                                value={form.data.email ?? ''}
                                onChange={(event) => form.setData('email', event.target.value)}
                            />
                            {form.errors.email && <p className="text-sm text-red-500">{form.errors.email}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="staff-phone">Telepon</Label>
                            <Input
                                id="staff-phone"
                                value={form.data.phone ?? ''}
                                onChange={(event) => form.setData('phone', event.target.value)}
                            />
                            {form.errors.phone && <p className="text-sm text-red-500">{form.errors.phone}</p>}
                        </div>
                    </div>

                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            {editing ? 'Simpan perubahan' : 'Tambah staff'}
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
