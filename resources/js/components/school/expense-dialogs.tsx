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
import type { VendorRow } from '@/types/school';

const selectClass =
    'h-10 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

export function VendorDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) {
    const form = useForm({ code: '', name: '', contact_name: '', phone: '', email: '' });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/school/expenses/vendors', {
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
                    <DialogTitle>Tambah vendor</DialogTitle>
                    <DialogDescription>Pemasok untuk pembelian dan pengeluaran sekolah.</DialogDescription>
                </DialogHeader>
                <form onSubmit={submit} className="space-y-4">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div className="space-y-1.5">
                            <Label htmlFor="vendor-code">Kode</Label>
                            <Input
                                id="vendor-code"
                                value={form.data.code}
                                onChange={(event) => form.setData('code', event.target.value)}
                                placeholder="VND-01"
                            />
                            {form.errors.code && <p className="text-sm text-red-500">{form.errors.code}</p>}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="vendor-name">Nama</Label>
                            <Input
                                id="vendor-name"
                                value={form.data.name}
                                onChange={(event) => form.setData('name', event.target.value)}
                            />
                            {form.errors.name && <p className="text-sm text-red-500">{form.errors.name}</p>}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="vendor-contact">Kontak</Label>
                            <Input
                                id="vendor-contact"
                                value={form.data.contact_name}
                                onChange={(event) => form.setData('contact_name', event.target.value)}
                            />
                            {form.errors.contact_name && (
                                <p className="text-sm text-red-500">{form.errors.contact_name}</p>
                            )}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="vendor-phone">Telepon</Label>
                            <Input
                                id="vendor-phone"
                                value={form.data.phone}
                                onChange={(event) => form.setData('phone', event.target.value)}
                            />
                            {form.errors.phone && <p className="text-sm text-red-500">{form.errors.phone}</p>}
                        </div>
                        <div className="space-y-1.5 sm:col-span-2">
                            <Label htmlFor="vendor-email">Email</Label>
                            <Input
                                id="vendor-email"
                                type="email"
                                value={form.data.email}
                                onChange={(event) => form.setData('email', event.target.value)}
                            />
                            {form.errors.email && <p className="text-sm text-red-500">{form.errors.email}</p>}
                        </div>
                    </div>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            Simpan vendor
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}

export function ExpenseDialog({
    open,
    onOpenChange,
    vendors,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    vendors: VendorRow[];
}) {
    const form = useForm({
        vendor_id: vendors[0] ? String(vendors[0].id) : '',
        category: '',
        description: '',
        amount: '',
        expense_date: new Date().toISOString().slice(0, 10),
    });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/school/expenses', {
            preserveScroll: true,
            onSuccess: () => {
                onOpenChange(false);
                form.reset('description', 'amount', 'category');
            },
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-w-lg">
                <DialogHeader>
                    <DialogTitle>Buat pengeluaran</DialogTitle>
                    <DialogDescription>Pengeluaran dimulai sebagai draft dan perlu disetujui.</DialogDescription>
                </DialogHeader>
                <form onSubmit={submit} className="space-y-4">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div className="space-y-1.5">
                            <Label htmlFor="expense-vendor">Vendor</Label>
                            <select
                                id="expense-vendor"
                                className={selectClass}
                                value={form.data.vendor_id}
                                onChange={(event) => form.setData('vendor_id', event.target.value)}
                            >
                                <option value="">Tanpa vendor</option>
                                {vendors.map((vendor) => (
                                    <option key={vendor.id} value={vendor.id}>
                                        {vendor.name}
                                    </option>
                                ))}
                            </select>
                            {form.errors.vendor_id && <p className="text-sm text-red-500">{form.errors.vendor_id}</p>}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="expense-category">Kategori</Label>
                            <Input
                                id="expense-category"
                                value={form.data.category}
                                onChange={(event) => form.setData('category', event.target.value)}
                                placeholder="atk / operasional"
                            />
                            {form.errors.category && <p className="text-sm text-red-500">{form.errors.category}</p>}
                        </div>
                        <div className="space-y-1.5 sm:col-span-2">
                            <Label htmlFor="expense-description">Deskripsi</Label>
                            <Input
                                id="expense-description"
                                value={form.data.description}
                                onChange={(event) => form.setData('description', event.target.value)}
                            />
                            {form.errors.description && (
                                <p className="text-sm text-red-500">{form.errors.description}</p>
                            )}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="expense-amount">Nominal</Label>
                            <Input
                                id="expense-amount"
                                type="number"
                                min={0}
                                value={form.data.amount}
                                onChange={(event) => form.setData('amount', event.target.value)}
                            />
                            {form.errors.amount && <p className="text-sm text-red-500">{form.errors.amount}</p>}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="expense-date">Tanggal</Label>
                            <Input
                                id="expense-date"
                                type="date"
                                value={form.data.expense_date}
                                onChange={(event) => form.setData('expense_date', event.target.value)}
                            />
                            {form.errors.expense_date && (
                                <p className="text-sm text-red-500">{form.errors.expense_date}</p>
                            )}
                        </div>
                    </div>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            Simpan pengeluaran
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
