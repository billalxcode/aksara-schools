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
import type { AccountRow } from '@/types/school';
import { rupiah } from '@/utils/finance';

const selectClass =
    'h-10 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

const typeLabel = (value: string) =>
    ({ asset: 'Aset', liability: 'Kewajiban', equity: 'Ekuitas', revenue: 'Pendapatan', expense: 'Beban' })[value] ??
    value;

export function AccountDialog({
    open,
    onOpenChange,
    types,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    types: string[];
}) {
    const form = useForm({ code: '', name: '', type: types[0] ?? 'asset' });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/school/accounting/accounts', {
            preserveScroll: true,
            onSuccess: () => {
                onOpenChange(false);
                form.reset();
            },
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-w-md">
                <DialogHeader>
                    <DialogTitle>Tambah akun</DialogTitle>
                    <DialogDescription>Akun buku besar dengan kode unik per sekolah.</DialogDescription>
                </DialogHeader>
                <form onSubmit={submit} className="space-y-4">
                    <div className="space-y-1.5">
                        <Label htmlFor="account-code">Kode</Label>
                        <Input
                            id="account-code"
                            value={form.data.code}
                            onChange={(event) => form.setData('code', event.target.value)}
                            placeholder="1-100"
                        />
                        {form.errors.code && <p className="text-sm text-red-500">{form.errors.code}</p>}
                    </div>
                    <div className="space-y-1.5">
                        <Label htmlFor="account-name">Nama</Label>
                        <Input
                            id="account-name"
                            value={form.data.name}
                            onChange={(event) => form.setData('name', event.target.value)}
                            placeholder="Kas"
                        />
                        {form.errors.name && <p className="text-sm text-red-500">{form.errors.name}</p>}
                    </div>
                    <div className="space-y-1.5">
                        <Label htmlFor="account-type">Tipe</Label>
                        <select
                            id="account-type"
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
                        {form.errors.type && <p className="text-sm text-red-500">{form.errors.type}</p>}
                    </div>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            Simpan akun
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}

interface LineDraft {
    account_id: string;
    debit: string;
    credit: string;
    description: string;
}

const emptyLine: LineDraft = { account_id: '', debit: '', credit: '', description: '' };

export function JournalDialog({
    open,
    onOpenChange,
    accounts,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    accounts: AccountRow[];
}) {
    const [lines, setLines] = useState<LineDraft[]>([{ ...emptyLine }, { ...emptyLine }]);

    const form = useForm({
        entry_date: new Date().toISOString().slice(0, 10),
        description: '',
        lines: [] as LineDraft[],
    });

    const totalDebit = lines.reduce((sum, line) => sum + Number(line.debit || 0), 0);
    const totalCredit = lines.reduce((sum, line) => sum + Number(line.credit || 0), 0);
    const balanced = totalDebit > 0 && totalDebit === totalCredit;

    const updateLine = (index: number, change: Partial<LineDraft>) =>
        setLines((current) => current.map((line, i) => (i === index ? { ...line, ...change } : line)));

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.transform((data) => ({
            ...data,
            lines: lines.map((line) => ({ ...line, account_id: Number(line.account_id) || 0 })),
        }));
        form.post('/school/accounting/journals', {
            preserveScroll: true,
            onSuccess: () => {
                onOpenChange(false);
                setLines([{ ...emptyLine }, { ...emptyLine }]);
                form.reset('description');
            },
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-h-[90vh] max-w-3xl overflow-y-auto">
                <DialogHeader>
                    <DialogTitle>Buat jurnal</DialogTitle>
                    <DialogDescription>Total debit dan kredit harus sama sebelum disimpan.</DialogDescription>
                </DialogHeader>
                <form onSubmit={submit} className="space-y-4">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div className="space-y-1.5">
                            <Label htmlFor="journal-date">Tanggal</Label>
                            <Input
                                id="journal-date"
                                type="date"
                                value={form.data.entry_date}
                                onChange={(event) => form.setData('entry_date', event.target.value)}
                            />
                            {form.errors.entry_date && <p className="text-sm text-red-500">{form.errors.entry_date}</p>}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="journal-description">Deskripsi</Label>
                            <Input
                                id="journal-description"
                                value={form.data.description}
                                onChange={(event) => form.setData('description', event.target.value)}
                            />
                            {form.errors.description && (
                                <p className="text-sm text-red-500">{form.errors.description}</p>
                            )}
                        </div>
                    </div>

                    <div>
                        <div className="mb-2 flex items-center justify-between">
                            <Label>Baris jurnal</Label>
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
                                    className="grid gap-2 rounded-lg border border-gray-100 p-3 sm:grid-cols-[1.6fr_1fr_1fr_auto]"
                                >
                                    <select
                                        className={selectClass}
                                        value={line.account_id}
                                        onChange={(event) => updateLine(index, { account_id: event.target.value })}
                                        aria-label="Akun"
                                    >
                                        <option value="">Pilih akun</option>
                                        {accounts.map((account) => (
                                            <option key={account.id} value={account.id}>
                                                {account.code} - {account.name}
                                            </option>
                                        ))}
                                    </select>
                                    <Input
                                        type="number"
                                        min={0}
                                        placeholder="Debit"
                                        value={line.debit}
                                        onChange={(event) =>
                                            updateLine(index, { debit: event.target.value, credit: '' })
                                        }
                                    />
                                    <Input
                                        type="number"
                                        min={0}
                                        placeholder="Kredit"
                                        value={line.credit}
                                        onChange={(event) =>
                                            updateLine(index, { credit: event.target.value, debit: '' })
                                        }
                                    />
                                    <Button
                                        type="button"
                                        variant="ghost"
                                        size="icon"
                                        aria-label="Hapus baris"
                                        disabled={lines.length <= 2}
                                        onClick={() => setLines((current) => current.filter((_, i) => i !== index))}
                                    >
                                        ×
                                    </Button>
                                </div>
                            ))}
                        </div>
                        {form.errors.lines && <p className="mt-1 text-sm text-red-500">{form.errors.lines}</p>}
                    </div>

                    <div
                        className={`flex flex-wrap items-center justify-between gap-2 rounded-lg px-4 py-3 text-sm ${balanced ? 'bg-green-50 text-green-700' : 'bg-amber-50 text-amber-700'}`}
                    >
                        <span>
                            Debit {rupiah(String(totalDebit))} · Kredit {rupiah(String(totalCredit))}
                        </span>
                        <span className="font-medium">{balanced ? 'Seimbang' : 'Belum seimbang'}</span>
                    </div>

                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing || !balanced}>
                            Simpan jurnal
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
