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
import type { PersonOption } from '@/types/school';

const selectClass =
    'h-10 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

const localDateTime = (offsetMinutes = 0) => {
    const value = new Date(Date.now() + offsetMinutes * 60000);
    const pad = (part: number) => String(part).padStart(2, '0');

    return `${value.getFullYear()}-${pad(value.getMonth() + 1)}-${pad(value.getDate())}T${pad(value.getHours())}:${pad(value.getMinutes())}`;
};

export function EventDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) {
    const form = useForm({
        title: '',
        description: '',
        starts_at: localDateTime(),
        ends_at: localDateTime(60),
        location: '',
        capacity: '',
        is_public: false,
    });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/school/events', {
            preserveScroll: true,
            onSuccess: () => {
                onOpenChange(false);
                form.reset('title', 'description', 'location', 'capacity');
            },
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-h-[90vh] max-w-lg overflow-y-auto">
                <DialogHeader>
                    <DialogTitle>Buat event</DialogTitle>
                    <DialogDescription>
                        Event dimulai sebagai draft dan dapat diterbitkan setelah ditinjau.
                    </DialogDescription>
                </DialogHeader>
                <form onSubmit={submit} className="space-y-4">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div className="space-y-1.5 sm:col-span-2">
                            <Label htmlFor="event-title">Judul</Label>
                            <Input
                                id="event-title"
                                value={form.data.title}
                                onChange={(event) => form.setData('title', event.target.value)}
                            />
                            {form.errors.title && <p className="text-sm text-red-500">{form.errors.title}</p>}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="event-start">Mulai</Label>
                            <Input
                                id="event-start"
                                type="datetime-local"
                                value={form.data.starts_at}
                                onChange={(event) => form.setData('starts_at', event.target.value)}
                            />
                            {form.errors.starts_at && <p className="text-sm text-red-500">{form.errors.starts_at}</p>}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="event-end">Selesai</Label>
                            <Input
                                id="event-end"
                                type="datetime-local"
                                value={form.data.ends_at}
                                onChange={(event) => form.setData('ends_at', event.target.value)}
                            />
                            {form.errors.ends_at && <p className="text-sm text-red-500">{form.errors.ends_at}</p>}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="event-location">Lokasi</Label>
                            <Input
                                id="event-location"
                                value={form.data.location}
                                onChange={(event) => form.setData('location', event.target.value)}
                            />
                            {form.errors.location && <p className="text-sm text-red-500">{form.errors.location}</p>}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="event-capacity">Kapasitas</Label>
                            <Input
                                id="event-capacity"
                                type="number"
                                min={1}
                                value={form.data.capacity}
                                onChange={(event) => form.setData('capacity', event.target.value)}
                            />
                            {form.errors.capacity && <p className="text-sm text-red-500">{form.errors.capacity}</p>}
                        </div>
                        <div className="space-y-1.5 sm:col-span-2">
                            <Label htmlFor="event-description">Deskripsi</Label>
                            <textarea
                                id="event-description"
                                className="min-h-20 w-full rounded-[10px] border border-gray-300 bg-white px-3 py-2 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20"
                                value={form.data.description}
                                onChange={(event) => form.setData('description', event.target.value)}
                            />
                            {form.errors.description && (
                                <p className="text-sm text-red-500">{form.errors.description}</p>
                            )}
                        </div>
                        <label className="flex items-center gap-2 text-sm text-gray-700 sm:col-span-2">
                            <Checkbox
                                checked={form.data.is_public}
                                onCheckedChange={(checked) => form.setData('is_public', checked === true)}
                            />
                            Tandai sebagai event publik
                        </label>
                    </div>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            Simpan event
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}

export function RegistrationDialog({
    open,
    onOpenChange,
    eventID,
    students,
    teachers,
    staff,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    eventID: number;
    students: PersonOption[];
    teachers: PersonOption[];
    staff: PersonOption[];
}) {
    const [type, setType] = useState<'student' | 'teacher' | 'staff'>('student');
    const form = useForm({
        student_id: students[0] ? String(students[0].id) : '',
        teacher_id: '',
        staff_id: '',
        ticket_count: '1',
    });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.transform((data) => ({
            ...data,
            student_id: type === 'student' ? Number(data.student_id) || null : null,
            teacher_id: type === 'teacher' ? Number(data.teacher_id) || null : null,
            staff_id: type === 'staff' ? Number(data.staff_id) || null : null,
            ticket_count: Number(data.ticket_count),
        }));
        form.post(`/school/events/${eventID}/registrations`, {
            preserveScroll: true,
            onSuccess: () => onOpenChange(false),
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-w-md">
                <DialogHeader>
                    <DialogTitle>Daftarkan peserta</DialogTitle>
                    <DialogDescription>Satu peserta per pendaftaran; jumlah tiket 1-10.</DialogDescription>
                </DialogHeader>
                <form onSubmit={submit} className="space-y-4">
                    <div className="flex gap-2">
                        {(['student', 'teacher', 'staff'] as const).map((option) => (
                            <Button
                                key={option}
                                type="button"
                                size="sm"
                                variant={type === option ? 'default' : 'outline'}
                                onClick={() => setType(option)}
                            >
                                {option === 'student' ? 'Siswa' : option === 'teacher' ? 'Guru' : 'Staff'}
                            </Button>
                        ))}
                    </div>

                    <div className="space-y-1.5">
                        <Label htmlFor="registration-person">Peserta</Label>
                        {type === 'student' && (
                            <select
                                id="registration-person"
                                className={selectClass}
                                value={form.data.student_id}
                                onChange={(event) => form.setData('student_id', event.target.value)}
                            >
                                {students.map((option) => (
                                    <option key={option.id} value={option.id}>
                                        {option.name}
                                    </option>
                                ))}
                            </select>
                        )}
                        {type === 'teacher' && (
                            <select
                                id="registration-person"
                                className={selectClass}
                                value={form.data.teacher_id}
                                onChange={(event) => form.setData('teacher_id', event.target.value)}
                            >
                                <option value="">Pilih guru</option>
                                {teachers.map((option) => (
                                    <option key={option.id} value={option.id}>
                                        {option.name}
                                    </option>
                                ))}
                            </select>
                        )}
                        {type === 'staff' && (
                            <select
                                id="registration-person"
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

                    <div className="space-y-1.5">
                        <Label htmlFor="registration-tickets">Jumlah tiket</Label>
                        <Input
                            id="registration-tickets"
                            type="number"
                            min={1}
                            max={10}
                            value={form.data.ticket_count}
                            onChange={(event) => form.setData('ticket_count', event.target.value)}
                        />
                        {form.errors.ticket_count && <p className="text-sm text-red-500">{form.errors.ticket_count}</p>}
                    </div>

                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            Daftarkan
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
