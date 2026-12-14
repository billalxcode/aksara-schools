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
import { Label } from '@/components/ui/label';
import type { PersonOption, SubjectOption, TimetablePeriodOption } from '@/types/school';

interface Props {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    classes: PersonOption[];
    teachers: PersonOption[];
    subjects: SubjectOption[];
    periods: TimetablePeriodOption[];
}

const selectClass =
    'h-10 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

const days = [
    { value: '1', label: 'Senin' },
    { value: '2', label: 'Selasa' },
    { value: '3', label: 'Rabu' },
    { value: '4', label: 'Kamis' },
    { value: '5', label: 'Jumat' },
    { value: '6', label: 'Sabtu' },
];

export function ScheduleFormDialog({ open, onOpenChange, classes, teachers, subjects, periods }: Props) {
    const form = useForm({
        class_id: classes[0] ? String(classes[0].id) : '',
        subject_id: subjects[0] ? String(subjects[0].id) : '',
        teacher_id: teachers[0] ? String(teachers[0].id) : '',
        period_id: periods[0] ? String(periods[0].id) : '',
        day_of_week: '1',
    });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/school/schedule', {
            preserveScroll: true,
            onSuccess: () => onOpenChange(false),
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-w-lg">
                <DialogHeader>
                    <DialogTitle>Tambah slot jadwal</DialogTitle>
                    <DialogDescription>
                        Slot akan ditolak bila kelas atau guru sudah terisi pada jam yang sama.
                    </DialogDescription>
                </DialogHeader>

                <form onSubmit={submit} className="space-y-4">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div className="space-y-1.5 sm:col-span-2">
                            <Label htmlFor="slot-class">Kelas</Label>
                            <select
                                id="slot-class"
                                className={selectClass}
                                value={form.data.class_id}
                                onChange={(event) => form.setData('class_id', event.target.value)}
                            >
                                {classes.map((option) => (
                                    <option key={option.id} value={option.id}>
                                        {option.name}
                                    </option>
                                ))}
                            </select>
                            {form.errors.class_id && <p className="text-sm text-red-500">{form.errors.class_id}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="slot-subject">Mapel</Label>
                            <select
                                id="slot-subject"
                                className={selectClass}
                                value={form.data.subject_id}
                                onChange={(event) => form.setData('subject_id', event.target.value)}
                            >
                                {subjects.map((option) => (
                                    <option key={option.id} value={option.id}>
                                        {option.name}
                                    </option>
                                ))}
                            </select>
                            {form.errors.subject_id && <p className="text-sm text-red-500">{form.errors.subject_id}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="slot-teacher">Guru</Label>
                            <select
                                id="slot-teacher"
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
                            {form.errors.teacher_id && <p className="text-sm text-red-500">{form.errors.teacher_id}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="slot-period">Jam</Label>
                            <select
                                id="slot-period"
                                className={selectClass}
                                value={form.data.period_id}
                                onChange={(event) => form.setData('period_id', event.target.value)}
                            >
                                {periods.map((period) => (
                                    <option key={period.id} value={period.id}>
                                        {period.name}
                                    </option>
                                ))}
                            </select>
                            {form.errors.period_id && <p className="text-sm text-red-500">{form.errors.period_id}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="slot-day">Hari</Label>
                            <select
                                id="slot-day"
                                className={selectClass}
                                value={form.data.day_of_week}
                                onChange={(event) => form.setData('day_of_week', event.target.value)}
                            >
                                {days.map((day) => (
                                    <option key={day.value} value={day.value}>
                                        {day.label}
                                    </option>
                                ))}
                            </select>
                            {form.errors.day_of_week && (
                                <p className="text-sm text-red-500">{form.errors.day_of_week}</p>
                            )}
                        </div>
                    </div>

                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            Tambah slot
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
