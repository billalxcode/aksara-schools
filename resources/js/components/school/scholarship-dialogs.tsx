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
import type { ScholarshipAwardRow, ScholarshipProgramRow, StudentOption } from '@/types/school';

const selectClass =
    'h-10 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

const typeLabel = (value: string) =>
    ({ scholarship: 'Beasiswa', discount: 'Diskon', waiver: 'Keringanan' })[value] ?? value;

export function ScholarshipProgramDialog({
    open,
    onOpenChange,
    types,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    types: string[];
}) {
    const form = useForm({ code: '', name: '', type: 'scholarship', value_type: 'percentage', value: '' });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/school/scholarships/programs', {
            preserveScroll: true,
            onSuccess: () => {
                onOpenChange(false);
                form.reset();
            },
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-w-lg">
                <DialogHeader>
                    <DialogTitle>Buat program beasiswa</DialogTitle>
                    <DialogDescription>Program menentukan potongan berupa persentase atau nominal.</DialogDescription>
                </DialogHeader>
                <form onSubmit={submit} className="space-y-4">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div className="space-y-1.5">
                            <Label htmlFor="program-code">Kode</Label>
                            <Input
                                id="program-code"
                                value={form.data.code}
                                onChange={(event) => form.setData('code', event.target.value)}
                                placeholder="prestasi"
                            />
                            {form.errors.code && <p className="text-sm text-red-500">{form.errors.code}</p>}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="program-name">Nama</Label>
                            <Input
                                id="program-name"
                                value={form.data.name}
                                onChange={(event) => form.setData('name', event.target.value)}
                                placeholder="Beasiswa Prestasi"
                            />
                            {form.errors.name && <p className="text-sm text-red-500">{form.errors.name}</p>}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="program-type">Tipe</Label>
                            <select
                                id="program-type"
                                className={selectClass}
                                value={form.data.type}
                                onChange={(event) => form.setData('type', event.target.value)}
                            >
                                {types.map((type) => (
                                    <option key={type} value={type}>
                                        {typeLabel(type)}
                                    </option>
                                ))}
                            </select>
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="program-value-type">Bentuk nilai</Label>
                            <select
                                id="program-value-type"
                                className={selectClass}
                                value={form.data.value_type}
                                onChange={(event) => form.setData('value_type', event.target.value)}
                            >
                                <option value="percentage">Persentase</option>
                                <option value="amount">Nominal</option>
                            </select>
                        </div>
                        <div className="space-y-1.5 sm:col-span-2">
                            <Label htmlFor="program-value">Nilai</Label>
                            <Input
                                id="program-value"
                                type="number"
                                min={0}
                                value={form.data.value}
                                onChange={(event) => form.setData('value', event.target.value)}
                                placeholder={form.data.value_type === 'percentage' ? '25' : '500000'}
                            />
                            {form.errors.value && <p className="text-sm text-red-500">{form.errors.value}</p>}
                        </div>
                    </div>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            Simpan program
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}

export function ScholarshipAwardDialog({
    open,
    onOpenChange,
    programs,
    students,
    years,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    programs: ScholarshipProgramRow[];
    students: StudentOption[];
    years: { id: number; label: string }[];
}) {
    const form = useForm({
        program_id: programs[0] ? String(programs[0].id) : '',
        student_id: students[0] ? String(students[0].id) : '',
        academic_year_id: years[0] ? String(years[0].id) : '',
        awarded_on: new Date().toISOString().slice(0, 10),
        note: '',
    });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/school/scholarships/awards', {
            preserveScroll: true,
            onSuccess: () => {
                onOpenChange(false);
                form.reset('note');
            },
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-w-lg">
                <DialogHeader>
                    <DialogTitle>Beri beasiswa</DialogTitle>
                    <DialogDescription>Satu program hanya boleh aktif sekali per siswa.</DialogDescription>
                </DialogHeader>
                <form onSubmit={submit} className="space-y-4">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div className="space-y-1.5">
                            <Label htmlFor="award-program">Program</Label>
                            <select
                                id="award-program"
                                className={selectClass}
                                value={form.data.program_id}
                                onChange={(event) => form.setData('program_id', event.target.value)}
                            >
                                {programs.map((program) => (
                                    <option key={program.id} value={program.id}>
                                        {program.name}
                                    </option>
                                ))}
                            </select>
                            {form.errors.program_id && <p className="text-sm text-red-500">{form.errors.program_id}</p>}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="award-student">Siswa</Label>
                            <select
                                id="award-student"
                                className={selectClass}
                                value={form.data.student_id}
                                onChange={(event) => form.setData('student_id', event.target.value)}
                            >
                                {students.map((student) => (
                                    <option key={student.id} value={student.id}>
                                        {student.name} ({student.nis})
                                    </option>
                                ))}
                            </select>
                            {form.errors.student_id && <p className="text-sm text-red-500">{form.errors.student_id}</p>}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="award-year">Tahun ajaran</Label>
                            <select
                                id="award-year"
                                className={selectClass}
                                value={form.data.academic_year_id}
                                onChange={(event) => form.setData('academic_year_id', event.target.value)}
                            >
                                {years.map((year) => (
                                    <option key={year.id} value={year.id}>
                                        {year.label}
                                    </option>
                                ))}
                            </select>
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="award-date">Tanggal</Label>
                            <Input
                                id="award-date"
                                type="date"
                                value={form.data.awarded_on}
                                onChange={(event) => form.setData('awarded_on', event.target.value)}
                            />
                            {form.errors.awarded_on && <p className="text-sm text-red-500">{form.errors.awarded_on}</p>}
                        </div>
                        <div className="space-y-1.5 sm:col-span-2">
                            <Label htmlFor="award-note">Catatan</Label>
                            <Input
                                id="award-note"
                                value={form.data.note}
                                onChange={(event) => form.setData('note', event.target.value)}
                            />
                            {form.errors.note && <p className="text-sm text-red-500">{form.errors.note}</p>}
                        </div>
                    </div>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            Berikan
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}

export function EndAwardDialog({
    open,
    onOpenChange,
    award,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    award: ScholarshipAwardRow | null;
}) {
    const form = useForm({ status: 'ended', ended_on: new Date().toISOString().slice(0, 10) });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        if (!award) {
            return;
        }
        form.post(`/school/scholarships/awards/${award.id}/end`, {
            preserveScroll: true,
            onSuccess: () => onOpenChange(false),
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-w-md">
                <DialogHeader>
                    <DialogTitle>Tutup beasiswa</DialogTitle>
                    <DialogDescription>
                        {award?.student} · {award?.program}
                    </DialogDescription>
                </DialogHeader>
                <form onSubmit={submit} className="space-y-4">
                    <div className="space-y-1.5">
                        <Label htmlFor="end-status">Status</Label>
                        <select
                            id="end-status"
                            className={selectClass}
                            value={form.data.status}
                            onChange={(event) => form.setData('status', event.target.value)}
                        >
                            <option value="ended">Selesai</option>
                            <option value="revoked">Dicabut</option>
                        </select>
                        {form.errors.status && <p className="text-sm text-red-500">{form.errors.status}</p>}
                    </div>
                    <div className="space-y-1.5">
                        <Label htmlFor="end-date">Tanggal</Label>
                        <Input
                            id="end-date"
                            type="date"
                            value={form.data.ended_on}
                            onChange={(event) => form.setData('ended_on', event.target.value)}
                        />
                        {form.errors.ended_on && <p className="text-sm text-red-500">{form.errors.ended_on}</p>}
                    </div>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" variant="destructive" disabled={form.processing}>
                            Tutup
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
