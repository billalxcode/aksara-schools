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
import type { MeetingRow, PersonOption } from '@/types/school';

const selectClass =
    'h-10 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

const textareaClass =
    'min-h-24 w-full rounded-[10px] border border-gray-300 bg-white px-3 py-2 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

const localDateTime = (offsetMinutes = 0) => {
    const value = new Date(Date.now() + offsetMinutes * 60000);
    const pad = (part: number) => String(part).padStart(2, '0');

    return `${value.getFullYear()}-${pad(value.getMonth() + 1)}-${pad(value.getDate())}T${pad(value.getHours())}:${pad(value.getMinutes())}`;
};

export function MeetingSlotDialog({
    open,
    onOpenChange,
    teachers,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    teachers: PersonOption[];
}) {
    const form = useForm({
        teacher_id: teachers[0] ? String(teachers[0].id) : '',
        starts_at: localDateTime(60),
        ends_at: localDateTime(120),
        location: '',
    });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/school/meetings', {
            preserveScroll: true,
            onSuccess: () => {
                onOpenChange(false);
                form.reset('location');
            },
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-w-md">
                <DialogHeader>
                    <DialogTitle>Buat slot pertemuan</DialogTitle>
                    <DialogDescription>Slot tersedia untuk dipesan orang tua.</DialogDescription>
                </DialogHeader>
                <form onSubmit={submit} className="space-y-4">
                    <div className="space-y-1.5">
                        <Label htmlFor="slot-teacher">Guru</Label>
                        <select
                            id="slot-teacher"
                            className={selectClass}
                            value={form.data.teacher_id}
                            onChange={(event) => form.setData('teacher_id', event.target.value)}
                        >
                            {teachers.map((teacher) => (
                                <option key={teacher.id} value={teacher.id}>
                                    {teacher.name}
                                </option>
                            ))}
                        </select>
                        {form.errors.teacher_id && <p className="text-sm text-red-500">{form.errors.teacher_id}</p>}
                    </div>
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div className="space-y-1.5">
                            <Label htmlFor="slot-start">Mulai</Label>
                            <Input
                                id="slot-start"
                                type="datetime-local"
                                value={form.data.starts_at}
                                onChange={(event) => form.setData('starts_at', event.target.value)}
                            />
                            {form.errors.starts_at && <p className="text-sm text-red-500">{form.errors.starts_at}</p>}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="slot-end">Selesai</Label>
                            <Input
                                id="slot-end"
                                type="datetime-local"
                                value={form.data.ends_at}
                                onChange={(event) => form.setData('ends_at', event.target.value)}
                            />
                            {form.errors.ends_at && <p className="text-sm text-red-500">{form.errors.ends_at}</p>}
                        </div>
                    </div>
                    <div className="space-y-1.5">
                        <Label htmlFor="slot-location">Lokasi</Label>
                        <Input
                            id="slot-location"
                            value={form.data.location}
                            onChange={(event) => form.setData('location', event.target.value)}
                            placeholder="Ruang guru / online"
                        />
                        {form.errors.location && <p className="text-sm text-red-500">{form.errors.location}</p>}
                    </div>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            Simpan slot
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}

export function MeetingBookDialog({
    open,
    onOpenChange,
    meeting,
    students,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    meeting: MeetingRow | null;
    students: PersonOption[];
}) {
    const form = useForm({ student_id: students[0] ? String(students[0].id) : '', agenda: '' });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        if (!meeting) {
            return;
        }
        form.post(`/school/meetings/${meeting.id}/book`, {
            preserveScroll: true,
            onSuccess: () => {
                onOpenChange(false);
                form.reset('agenda');
            },
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-w-md">
                <DialogHeader>
                    <DialogTitle>Pesan pertemuan</DialogTitle>
                    <DialogDescription>
                        {meeting?.teacher ? `Dengan ${meeting.teacher}` : 'Pilih siswa dan agenda'}
                    </DialogDescription>
                </DialogHeader>
                <form onSubmit={submit} className="space-y-4">
                    <div className="space-y-1.5">
                        <Label htmlFor="book-student">Siswa</Label>
                        <select
                            id="book-student"
                            className={selectClass}
                            value={form.data.student_id}
                            onChange={(event) => form.setData('student_id', event.target.value)}
                        >
                            {students.map((student) => (
                                <option key={student.id} value={student.id}>
                                    {student.name}
                                </option>
                            ))}
                        </select>
                        {form.errors.student_id && <p className="text-sm text-red-500">{form.errors.student_id}</p>}
                    </div>
                    <div className="space-y-1.5">
                        <Label htmlFor="book-agenda">Agenda</Label>
                        <textarea
                            id="book-agenda"
                            className={textareaClass}
                            value={form.data.agenda}
                            onChange={(event) => form.setData('agenda', event.target.value)}
                        />
                        {form.errors.agenda && <p className="text-sm text-red-500">{form.errors.agenda}</p>}
                    </div>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            Pesan
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}

export function MeetingCompleteDialog({
    open,
    onOpenChange,
    meeting,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    meeting: MeetingRow | null;
}) {
    const form = useForm({ notes: '' });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        if (!meeting) {
            return;
        }
        form.post(`/school/meetings/${meeting.id}/complete`, {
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
                    <DialogTitle>Selesaikan pertemuan</DialogTitle>
                    <DialogDescription>
                        {meeting?.student ? `Dengan wali ${meeting.student}` : 'Catat hasil pertemuan'}
                    </DialogDescription>
                </DialogHeader>
                <form onSubmit={submit} className="space-y-4">
                    <div className="space-y-1.5">
                        <Label htmlFor="complete-notes">Catatan hasil</Label>
                        <textarea
                            id="complete-notes"
                            className={textareaClass}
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
                            Selesaikan
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
