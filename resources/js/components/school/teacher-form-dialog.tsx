import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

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
import type { TeacherRow } from '@/types/school';
import { employmentTypeLabel } from '@/utils/employment';

interface Props {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    employmentTypes: string[];
    teacher?: TeacherRow | null;
}

export const selectClass =
    'h-10 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

export function TeacherFormDialog({ open, onOpenChange, employmentTypes, teacher }: Props) {
    const editing = Boolean(teacher);

    const form = useForm({
        name: teacher?.name ?? '',
        employee_number: teacher?.employee_number ?? '',
        nuptk: teacher?.nuptk ?? '',
        gender: teacher?.gender ?? 'male',
        email: teacher?.email ?? '',
        phone: teacher?.phone ?? '',
        employment_type: teacher?.employment_type ?? 'permanent',
    });

    const submit = (event: FormEvent) => {
        event.preventDefault();

        const options = { preserveScroll: true, onSuccess: () => onOpenChange(false) };
        if (teacher) {
            form.put(`/school/teachers/${teacher.id}`, options);

            return;
        }

        form.post('/school/teachers', options);
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-w-lg">
                <DialogHeader>
                    <DialogTitle>{editing ? 'Edit guru' : 'Tambah guru'}</DialogTitle>
                    <DialogDescription>Identitas dan status kepegawaian guru.</DialogDescription>
                </DialogHeader>

                <form onSubmit={submit} className="space-y-4">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div className="space-y-1.5 sm:col-span-2">
                            <Label htmlFor="teacher-name">Nama lengkap</Label>
                            <Input
                                id="teacher-name"
                                value={form.data.name}
                                onChange={(event) => form.setData('name', event.target.value)}
                            />
                            {form.errors.name && <p className="text-sm text-red-500">{form.errors.name}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="teacher-nip">NIP</Label>
                            <Input
                                id="teacher-nip"
                                value={form.data.employee_number}
                                onChange={(event) => form.setData('employee_number', event.target.value)}
                            />
                            {form.errors.employee_number && (
                                <p className="text-sm text-red-500">{form.errors.employee_number}</p>
                            )}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="teacher-nuptk">NUPTK</Label>
                            <Input
                                id="teacher-nuptk"
                                value={form.data.nuptk ?? ''}
                                onChange={(event) => form.setData('nuptk', event.target.value)}
                            />
                            {form.errors.nuptk && <p className="text-sm text-red-500">{form.errors.nuptk}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="teacher-gender">Jenis kelamin</Label>
                            <select
                                id="teacher-gender"
                                className={selectClass}
                                value={form.data.gender}
                                onChange={(event) => form.setData('gender', event.target.value as 'male' | 'female')}
                            >
                                <option value="male">Laki-laki</option>
                                <option value="female">Perempuan</option>
                            </select>
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="teacher-employment">Kepegawaian</Label>
                            <select
                                id="teacher-employment"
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
                            <Label htmlFor="teacher-email">Email</Label>
                            <Input
                                id="teacher-email"
                                type="email"
                                value={form.data.email ?? ''}
                                onChange={(event) => form.setData('email', event.target.value)}
                            />
                            {form.errors.email && <p className="text-sm text-red-500">{form.errors.email}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="teacher-phone">Telepon</Label>
                            <Input
                                id="teacher-phone"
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
                            {editing ? 'Simpan perubahan' : 'Tambah guru'}
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
