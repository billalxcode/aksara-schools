import { useForm } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';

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
import type { PersonOption } from '@/types/school';
import { rupiah } from '@/utils/finance';

const selectClass =
    'h-10 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

export function PayrollRunDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) {
    const form = useForm({ period: new Date().toISOString().slice(0, 7), note: '' });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/school/payroll', {
            preserveScroll: true,
            onSuccess: () => {
                onOpenChange(false);
                form.reset('note');
            },
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-w-md">
                <DialogHeader>
                    <DialogTitle>Buat periode payroll</DialogTitle>
                    <DialogDescription>Satu periode hanya boleh dibuat sekali.</DialogDescription>
                </DialogHeader>
                <form onSubmit={submit} className="space-y-4">
                    <div className="space-y-1.5">
                        <Label htmlFor="run-period">Periode</Label>
                        <Input
                            id="run-period"
                            type="month"
                            value={form.data.period}
                            onChange={(event) => form.setData('period', event.target.value)}
                        />
                        {form.errors.period && <p className="text-sm text-red-500">{form.errors.period}</p>}
                    </div>
                    <div className="space-y-1.5">
                        <Label htmlFor="run-note">Catatan</Label>
                        <Input
                            id="run-note"
                            value={form.data.note}
                            onChange={(event) => form.setData('note', event.target.value)}
                        />
                        {form.errors.note && <p className="text-sm text-red-500">{form.errors.note}</p>}
                    </div>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            Simpan
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}

export function PayrollItemDialog({
    open,
    onOpenChange,
    runId,
    teachers,
    staff,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    runId: number;
    teachers: PersonOption[];
    staff: PersonOption[];
}) {
    const [employeeType, setEmployeeType] = useState<'guru' | 'staff'>('guru');
    const form = useForm({
        teacher_id: teachers[0] ? String(teachers[0].id) : '',
        staff_id: '',
        base_salary: '',
        allowances: '',
        deductions: '',
        note: '',
    });

    const net =
        Number(form.data.base_salary || 0) + Number(form.data.allowances || 0) - Number(form.data.deductions || 0);

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.transform((data) => ({
            ...data,
            teacher_id: employeeType === 'guru' ? Number(data.teacher_id) || null : null,
            staff_id: employeeType === 'staff' ? Number(data.staff_id) || null : null,
        }));
        form.post(`/school/payroll/${runId}/items`, {
            preserveScroll: true,
            onSuccess: () => {
                onOpenChange(false);
                form.reset('base_salary', 'allowances', 'deductions', 'note');
            },
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-w-lg">
                <DialogHeader>
                    <DialogTitle>Tambah item payroll</DialogTitle>
                    <DialogDescription>Pilih pegawai dan isi komponen gaji.</DialogDescription>
                </DialogHeader>
                <form onSubmit={submit} className="space-y-4">
                    <div className="flex gap-2">
                        {(['guru', 'staff'] as const).map((type) => (
                            <Button
                                key={type}
                                type="button"
                                size="sm"
                                variant={employeeType === type ? 'default' : 'outline'}
                                onClick={() => setEmployeeType(type)}
                            >
                                {type === 'guru' ? 'Guru' : 'Staff'}
                            </Button>
                        ))}
                    </div>

                    <div className="space-y-1.5">
                        <Label htmlFor="item-employee">Pegawai</Label>
                        {employeeType === 'guru' ? (
                            <select
                                id="item-employee"
                                className={selectClass}
                                value={form.data.teacher_id}
                                onChange={(event) => form.setData('teacher_id', event.target.value)}
                            >
                                {teachers.map((option) => (
                                    <option key={option.id} value={option.id}>
                                        {option.name}
                                    </option>
                                ))}
                            </select>
                        ) : (
                            <select
                                id="item-employee"
                                className={selectClass}
                                value={form.data.staff_id}
                                onChange={(event) => form.setData('staff_id', event.target.value)}
                            >
                                <option value="">Pilih staff</option>
                                {staff.map((option) => (
                                    <option key={option.id} value={option.id}>
                                        {option.name}
                                    </option>
                                ))}
                            </select>
                        )}
                    </div>

                    <div className="grid gap-4 sm:grid-cols-3">
                        <div className="space-y-1.5">
                            <Label htmlFor="item-base">Gaji pokok</Label>
                            <Input
                                id="item-base"
                                type="number"
                                min={0}
                                value={form.data.base_salary}
                                onChange={(event) => form.setData('base_salary', event.target.value)}
                            />
                            {form.errors.base_salary && (
                                <p className="text-sm text-red-500">{form.errors.base_salary}</p>
                            )}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="item-allowances">Tunjangan</Label>
                            <Input
                                id="item-allowances"
                                type="number"
                                min={0}
                                value={form.data.allowances}
                                onChange={(event) => form.setData('allowances', event.target.value)}
                            />
                            {form.errors.allowances && <p className="text-sm text-red-500">{form.errors.allowances}</p>}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="item-deductions">Potongan</Label>
                            <Input
                                id="item-deductions"
                                type="number"
                                min={0}
                                value={form.data.deductions}
                                onChange={(event) => form.setData('deductions', event.target.value)}
                            />
                            {form.errors.deductions && <p className="text-sm text-red-500">{form.errors.deductions}</p>}
                        </div>
                    </div>

                    <div className="rounded-lg bg-gray-50 px-4 py-3 text-sm">
                        <span className="text-gray-500">Gaji bersih: </span>
                        <span className="font-semibold text-gray-800">{rupiah(String(net))}</span>
                    </div>

                    <div className="space-y-1.5">
                        <Label htmlFor="item-note">Catatan</Label>
                        <Input
                            id="item-note"
                            value={form.data.note}
                            onChange={(event) => form.setData('note', event.target.value)}
                        />
                        {form.errors.note && <p className="text-sm text-red-500">{form.errors.note}</p>}
                    </div>

                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            Tambah
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
