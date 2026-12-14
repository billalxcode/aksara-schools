import { useForm } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';

import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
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
import type { MemberOption } from '@/types/school';

export function AnnouncementFormDialog({
    open,
    onOpenChange,
    members,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    members: MemberOption[];
}) {
    const form = useForm({
        title: '',
        body: '',
        pinned: false,
        urgent: false,
        recipient_ids: [] as number[],
    });
    const [search, setSearch] = useState('');

    const filtered = members.filter((member) => {
        const term = search.trim().toLowerCase();

        return term === '' || member.name.toLowerCase().includes(term) || member.email.toLowerCase().includes(term);
    });

    const toggle = (id: number) => {
        form.setData(
            'recipient_ids',
            form.data.recipient_ids.includes(id)
                ? form.data.recipient_ids.filter((value) => value !== id)
                : [...form.data.recipient_ids, id],
        );
    };

    const selectAllFiltered = () => {
        const ids = new Set([...form.data.recipient_ids, ...filtered.map((member) => member.id)]);
        form.setData('recipient_ids', [...ids]);
    };

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/school/announcements', {
            preserveScroll: true,
            onSuccess: () => {
                onOpenChange(false);
                form.reset();
                setSearch('');
            },
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-h-[90vh] max-w-2xl overflow-y-auto">
                <DialogHeader>
                    <DialogTitle>Tulis pengumuman</DialogTitle>
                    <DialogDescription>Draft dapat diterbitkan setelah ditinjau.</DialogDescription>
                </DialogHeader>

                <form onSubmit={submit} className="space-y-4">
                    <div className="space-y-1.5">
                        <Label htmlFor="announcement-title">Judul</Label>
                        <Input
                            id="announcement-title"
                            value={form.data.title}
                            onChange={(event) => form.setData('title', event.target.value)}
                        />
                        {form.errors.title && <p className="text-sm text-red-500">{form.errors.title}</p>}
                    </div>

                    <div className="space-y-1.5">
                        <Label htmlFor="announcement-body">Isi</Label>
                        <textarea
                            id="announcement-body"
                            className="min-h-32 w-full rounded-[10px] border border-gray-300 bg-white px-3 py-2 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20"
                            value={form.data.body}
                            onChange={(event) => form.setData('body', event.target.value)}
                        />
                        {form.errors.body && <p className="text-sm text-red-500">{form.errors.body}</p>}
                    </div>

                    <div className="flex flex-wrap gap-4">
                        <label className="flex items-center gap-2 text-sm text-gray-700">
                            <Checkbox
                                checked={form.data.pinned}
                                onCheckedChange={(checked) => form.setData('pinned', checked === true)}
                            />
                            Pin di atas
                        </label>
                        <label className="flex items-center gap-2 text-sm text-gray-700">
                            <Checkbox
                                checked={form.data.urgent}
                                onCheckedChange={(checked) => form.setData('urgent', checked === true)}
                            />
                            Tandai penting
                        </label>
                    </div>

                    <div>
                        <div className="mb-2 flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                            <Label>Penerima ({form.data.recipient_ids.length})</Label>
                            <div className="flex gap-2">
                                <Button type="button" size="sm" variant="ghost" onClick={selectAllFiltered}>
                                    Pilih semua hasil
                                </Button>
                                <Button
                                    type="button"
                                    size="sm"
                                    variant="ghost"
                                    onClick={() => form.setData('recipient_ids', [])}
                                >
                                    Kosongkan
                                </Button>
                            </div>
                        </div>
                        <Input
                            placeholder="Cari nama atau email..."
                            value={search}
                            onChange={(event) => setSearch(event.target.value)}
                        />
                        <div className="mt-2 max-h-52 space-y-1 overflow-y-auto rounded-lg border border-gray-100 p-2">
                            {filtered.length === 0 ? (
                                <p className="p-2 text-sm text-gray-500">Tidak ada anggota yang cocok.</p>
                            ) : (
                                filtered.map((member) => (
                                    <label
                                        key={member.id}
                                        className="flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 text-sm hover:bg-gray-50"
                                    >
                                        <Checkbox
                                            checked={form.data.recipient_ids.includes(member.id)}
                                            onCheckedChange={() => toggle(member.id)}
                                        />
                                        <span className="flex-1 truncate text-gray-700">{member.name}</span>
                                        <span className="truncate text-xs text-gray-400">{member.email}</span>
                                    </label>
                                ))
                            )}
                        </div>
                        {form.errors.recipient_ids && (
                            <p className="mt-1 text-sm text-red-500">{form.errors.recipient_ids}</p>
                        )}
                    </div>

                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            Simpan draft
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
