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
import type { ClassOption, StudentRow } from '@/types/school';

interface Props {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    classes: ClassOption[];
    student?: StudentRow | null;
}

const selectClass =
    'h-10 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

export function StudentFormDialog({ open, onOpenChange, classes, student }: Props) {
    const editing = Boolean(student);

    const form = useForm({
        name: student?.name ?? '',
        nis: student?.nis ?? '',
        nisn: student?.nisn ?? '',
        gender: student?.gender ?? 'male',
        date_of_birth: student?.date_of_birth ?? '',
        class_id: student?.class_id ? String(student.class_id) : '',
    });

    const submit = (event: FormEvent) => {
        event.preventDefault();

        const options = {
            preserveScroll: true,
            onSuccess: () => onOpenChange(false),
        };

        if (student) {
            form.put(`/school/students/${student.id}`, options);

            return;
        }

        form.post('/school/students', options);
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-w-lg">
                <DialogHeader>
                    <DialogTitle>{editing ? 'Edit siswa' : 'Tambah siswa'}</DialogTitle>
                    <DialogDescription>
                        {editing ? 'Perbarui identitas dan kelas siswa.' : 'Isi identitas siswa lalu simpan.'}
                    </DialogDescription>
                </DialogHeader>

                <form onSubmit={submit} className="space-y-4">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div className="space-y-1.5 sm:col-span-2">
                            <Label htmlFor="student-name">Nama lengkap</Label>
                            <Input
                                id="student-name"
                                value={form.data.name}
                                onChange={(event) => form.setData('name', event.target.value)}
                                aria-invalid={Boolean(form.errors.name)}
                            />
                            {form.errors.name && <p className="text-sm text-red-500">{form.errors.name}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="student-nis">NIS</Label>
                            <Input
                                id="student-nis"
                                value={form.data.nis}
                                onChange={(event) => form.setData('nis', event.target.value)}
                                aria-invalid={Boolean(form.errors.nis)}
                            />
                            {form.errors.nis && <p className="text-sm text-red-500">{form.errors.nis}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="student-nisn">NISN</Label>
                            <Input
                                id="student-nisn"
                                value={form.data.nisn ?? ''}
                                onChange={(event) => form.setData('nisn', event.target.value)}
                                aria-invalid={Boolean(form.errors.nisn)}
                            />
                            {form.errors.nisn && <p className="text-sm text-red-500">{form.errors.nisn}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="student-gender">Jenis kelamin</Label>
                            <select
                                id="student-gender"
                                className={selectClass}
                                value={form.data.gender}
                                onChange={(event) => form.setData('gender', event.target.value as 'male' | 'female')}
                            >
                                <option value="male">Laki-laki</option>
                                <option value="female">Perempuan</option>
                            </select>
                            {form.errors.gender && <p className="text-sm text-red-500">{form.errors.gender}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="student-dob">Tanggal lahir</Label>
                            <Input
                                id="student-dob"
                                type="date"
                                value={form.data.date_of_birth}
                                onChange={(event) => form.setData('date_of_birth', event.target.value)}
                                aria-invalid={Boolean(form.errors.date_of_birth)}
                            />
                            {form.errors.date_of_birth && (
                                <p className="text-sm text-red-500">{form.errors.date_of_birth}</p>
                            )}
                        </div>

                        <div className="space-y-1.5 sm:col-span-2">
                            <Label htmlFor="student-class">Kelas</Label>
                            <select
                                id="student-class"
                                className={selectClass}
                                value={form.data.class_id}
                                onChange={(event) => form.setData('class_id', event.target.value)}
                            >
                                <option value="">Tanpa kelas</option>
                                {classes.map((option) => (
                                    <option key={option.id} value={option.id}>
                                        {option.name}
                                    </option>
                                ))}
                            </select>
                            {form.errors.class_id && <p className="text-sm text-red-500">{form.errors.class_id}</p>}
                        </div>
                    </div>

                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            {editing ? 'Simpan perubahan' : 'Tambah siswa'}
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
