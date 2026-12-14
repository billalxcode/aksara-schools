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
import type { FeeTypeOption, StudentOption } from '@/types/school';

interface Props {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    students: StudentOption[];
    feeTypes: FeeTypeOption[];
    years: { id: number; label: string }[];
    terms: { id: number; name: string; sequence: number }[];
}

interface LineDraft {
    fee_type_id: string;
    description: string;
    amount: string;
}

const selectClass =
    'h-10 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

const emptyLine: LineDraft = { fee_type_id: '', description: '', amount: '' };

const rupiah = (value: string) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(
        Number(value || 0),
    );

export function InvoiceFormDialog({ open, onOpenChange, students, feeTypes, years, terms }: Props) {
    const [lines, setLines] = useState<LineDraft[]>([{ ...emptyLine }]);

    const form = useForm({
        student_id: students[0] ? String(students[0].id) : '',
        academic_year_id: years[0] ? String(years[0].id) : '',
        term_id: '',
        issued_on: new Date().toISOString().slice(0, 10),
        due_on: '',
        notes: '',
    });

    const total = lines.reduce((sum, line) => sum + Number(line.amount || 0), 0);
    const errors = form.errors as Record<string, string | undefined>;

    const updateLine = (index: number, change: Partial<LineDraft>) => {
        setLines((current) => current.map((line, i) => (i === index ? { ...line, ...change } : line)));
    };

    const selectFeeType = (index: number, feeTypeID: string) => {
        const feeType = feeTypes.find((option) => String(option.id) === feeTypeID);
        updateLine(index, {
            fee_type_id: feeTypeID,
            description: feeType?.name ?? '',
            amount: feeType?.default_amount ?? '',
        });
    };

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.transform((data) => ({
            ...data,
            lines: lines.map((line) => ({
                fee_type_id: line.fee_type_id ? Number(line.fee_type_id) : null,
                description: line.description,
                amount: line.amount,
            })),
        }));
        form.post('/school/invoices', {
            preserveScroll: true,
            onSuccess: () => {
                onOpenChange(false);
                setLines([{ ...emptyLine }]);
                form.reset('notes', 'due_on');
            },
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-h-[90vh] max-w-2xl overflow-y-auto">
                <DialogHeader>
                    <DialogTitle>Buat tagihan</DialogTitle>
                    <DialogDescription>Tagihan dimulai sebagai draft; terbitkan untuk memberi nomor.</DialogDescription>
                </DialogHeader>

                <form onSubmit={submit} className="space-y-4">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div className="space-y-1.5 sm:col-span-2">
                            <Label htmlFor="invoice-student">Siswa</Label>
                            <select
                                id="invoice-student"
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
                            <Label htmlFor="invoice-year">Tahun ajaran</Label>
                            <select
                                id="invoice-year"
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
                            <Label htmlFor="invoice-term">Semester</Label>
                            <select
                                id="invoice-term"
                                className={selectClass}
                                value={form.data.term_id}
                                onChange={(event) => form.setData('term_id', event.target.value)}
                            >
                                <option value="">Tanpa semester</option>
                                {terms.map((term) => (
                                    <option key={term.id} value={term.id}>
                                        {term.name} ({term.sequence})
                                    </option>
                                ))}
                            </select>
                            {form.errors.term_id && <p className="text-sm text-red-500">{form.errors.term_id}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="invoice-issued">Tanggal terbit</Label>
                            <Input
                                id="invoice-issued"
                                type="date"
                                value={form.data.issued_on}
                                onChange={(event) => form.setData('issued_on', event.target.value)}
                            />
                            {form.errors.issued_on && <p className="text-sm text-red-500">{form.errors.issued_on}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="invoice-due">Jatuh tempo</Label>
                            <Input
                                id="invoice-due"
                                type="date"
                                value={form.data.due_on}
                                onChange={(event) => form.setData('due_on', event.target.value)}
                            />
                            {form.errors.due_on && <p className="text-sm text-red-500">{form.errors.due_on}</p>}
                        </div>
                    </div>

                    <div>
                        <div className="mb-2 flex items-center justify-between">
                            <Label>Baris biaya</Label>
                            <Button
                                type="button"
                                size="sm"
                                variant="outline"
                                onClick={() => setLines((current) => [...current, { ...emptyLine }])}
                            >
                                Tambah baris
                            </Button>
                        </div>
                        <div className="space-y-2">
                            {lines.map((line, index) => (
                                <div
                                    key={index}
                                    className="grid gap-2 rounded-lg border border-gray-100 p-3 sm:grid-cols-[1fr_1.4fr_1fr_auto]"
                                >
                                    <select
                                        className={selectClass}
                                        value={line.fee_type_id}
                                        onChange={(event) => selectFeeType(index, event.target.value)}
                                        aria-label="Tipe biaya"
                                    >
                                        <option value="">Tipe biaya</option>
                                        {feeTypes.map((option) => (
                                            <option key={option.id} value={option.id}>
                                                {option.name}
                                            </option>
                                        ))}
                                    </select>
                                    <Input
                                        placeholder="Deskripsi"
                                        value={line.description}
                                        onChange={(event) => updateLine(index, { description: event.target.value })}
                                    />
                                    <Input
                                        type="number"
                                        min={0}
                                        placeholder="Nominal"
                                        value={line.amount}
                                        onChange={(event) => updateLine(index, { amount: event.target.value })}
                                    />
                                    <Button
                                        type="button"
                                        variant="ghost"
                                        size="icon"
                                        aria-label="Hapus baris"
                                        disabled={lines.length === 1}
                                        onClick={() => setLines((current) => current.filter((_, i) => i !== index))}
                                    >
                                        ×
                                    </Button>
                                </div>
                            ))}
                        </div>
                        {errors.lines && <p className="mt-1 text-sm text-red-500">{errors.lines}</p>}
                        <p className="mt-2 text-end text-sm font-semibold text-gray-800">
                            Total: {rupiah(String(total))}
                        </p>
                    </div>

                    <div className="space-y-1.5">
                        <Label htmlFor="invoice-notes">Catatan</Label>
                        <textarea
                            id="invoice-notes"
                            className="min-h-20 w-full rounded-[10px] border border-gray-300 bg-white px-3 py-2 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20"
                            value={form.data.notes}
                            onChange={(event) => form.setData('notes', event.target.value)}
                        />
                        {form.errors.notes && <p className="text-sm text-red-500">{form.errors.notes}</p>}
                    </div>

                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            Simpan tagihan
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
