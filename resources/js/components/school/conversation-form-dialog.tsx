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

const selectClass =
    'h-10 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

export function ConversationFormDialog({
    open,
    onOpenChange,
    members,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    members: MemberOption[];
}) {
    const form = useForm({ type: 'direct', title: '', member_ids: [] as number[] });
    const [search, setSearch] = useState('');

    const filtered = members.filter((member) => {
        const term = search.trim().toLowerCase();

        return term === '' || member.name.toLowerCase().includes(term);
    });

    const toggle = (id: number) =>
        form.setData(
            'member_ids',
            form.data.member_ids.includes(id)
                ? form.data.member_ids.filter((value) => value !== id)
                : [...form.data.member_ids, id],
        );

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/school/messages', {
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
            <DialogContent className="max-w-lg">
                <DialogHeader>
                    <DialogTitle>Percakapan baru</DialogTitle>
                    <DialogDescription>
                        Percakapan langsung berisi tepat satu lawan bicara; grup minimal dua anggota.
                    </DialogDescription>
                </DialogHeader>

                <form onSubmit={submit} className="space-y-4">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div className="space-y-1.5">
                            <Label htmlFor="conversation-type">Tipe</Label>
                            <select
                                id="conversation-type"
                                className={selectClass}
                                value={form.data.type}
                                onChange={(event) => form.setData('type', event.target.value)}
                            >
                                <option value="direct">Langsung</option>
                                <option value="group">Grup</option>
                            </select>
                            {form.errors.type && <p className="text-sm text-red-500">{form.errors.type}</p>}
                        </div>

                        {form.data.type === 'group' && (
                            <div className="space-y-1.5">
                                <Label htmlFor="conversation-title">Judul grup</Label>
                                <Input
                                    id="conversation-title"
                                    value={form.data.title}
                                    onChange={(event) => form.setData('title', event.target.value)}
                                />
                                {form.errors.title && <p className="text-sm text-red-500">{form.errors.title}</p>}
                            </div>
                        )}
                    </div>

                    <div>
                        <Label>Anggota ({form.data.member_ids.length})</Label>
                        <Input
                            className="mt-2"
                            placeholder="Cari anggota..."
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
                                            checked={form.data.member_ids.includes(member.id)}
                                            onCheckedChange={() => toggle(member.id)}
                                        />
                                        <span className="flex-1 truncate text-gray-700">{member.name}</span>
                                    </label>
                                ))
                            )}
                        </div>
                        {form.errors.member_ids && (
                            <p className="mt-1 text-sm text-red-500">{form.errors.member_ids}</p>
                        )}
                    </div>

                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            Buat percakapan
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
