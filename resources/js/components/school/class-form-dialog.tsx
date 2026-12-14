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
import type { AcademicYearOption, GradeOption, TrackOption } from '@/types/school';

interface Props {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    years: AcademicYearOption[];
    grades: GradeOption[];
    tracks: TrackOption[];
    defaultYearId: number;
}

const selectClass =
    'h-10 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

export function ClassFormDialog({ open, onOpenChange, years, grades, tracks, defaultYearId }: Props) {
    const form = useForm({
        academic_year_id: defaultYearId ? String(defaultYearId) : years[0] ? String(years[0].id) : '',
        grade_level_id: grades[0] ? String(grades[0].id) : '',
        track_id: '',
        section: '',
        code: '',
        display_name: '',
        capacity: '32',
    });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/school/classes', {
            preserveScroll: true,
            onSuccess: () => onOpenChange(false),
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-w-lg">
                <DialogHeader>
                    <DialogTitle>Tambah kelas</DialogTitle>
                    <DialogDescription>Kelas baru pada tahun ajaran yang dipilih.</DialogDescription>
                </DialogHeader>

                <form onSubmit={submit} className="space-y-4">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div className="space-y-1.5">
                            <Label htmlFor="class-year">Tahun ajaran</Label>
                            <select
                                id="class-year"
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
                            {form.errors.academic_year_id && (
                                <p className="text-sm text-red-500">{form.errors.academic_year_id}</p>
                            )}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="class-grade">Jenjang</Label>
                            <select
                                id="class-grade"
                                className={selectClass}
                                value={form.data.grade_level_id}
                                onChange={(event) => form.setData('grade_level_id', event.target.value)}
                            >
                                {grades.map((grade) => (
                                    <option key={grade.id} value={grade.id}>
                                        {grade.name}
                                    </option>
                                ))}
                            </select>
                            {form.errors.grade_level_id && (
                                <p className="text-sm text-red-500">{form.errors.grade_level_id}</p>
                            )}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="class-track">Track / Jurusan</Label>
                            <select
                                id="class-track"
                                className={selectClass}
                                value={form.data.track_id}
                                onChange={(event) => form.setData('track_id', event.target.value)}
                            >
                                <option value="">Tanpa track</option>
                                {tracks.map((track) => (
                                    <option key={track.id} value={track.id}>
                                        {track.name}
                                    </option>
                                ))}
                            </select>
                            {form.errors.track_id && <p className="text-sm text-red-500">{form.errors.track_id}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="class-section">Section</Label>
                            <Input
                                id="class-section"
                                value={form.data.section}
                                onChange={(event) => form.setData('section', event.target.value)}
                                placeholder="A"
                            />
                            {form.errors.section && <p className="text-sm text-red-500">{form.errors.section}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="class-code">Kode</Label>
                            <Input
                                id="class-code"
                                value={form.data.code}
                                onChange={(event) => form.setData('code', event.target.value)}
                                placeholder="7A"
                            />
                            {form.errors.code && <p className="text-sm text-red-500">{form.errors.code}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="class-capacity">Kapasitas</Label>
                            <Input
                                id="class-capacity"
                                type="number"
                                min={1}
                                max={200}
                                value={form.data.capacity}
                                onChange={(event) => form.setData('capacity', event.target.value)}
                            />
                            {form.errors.capacity && <p className="text-sm text-red-500">{form.errors.capacity}</p>}
                        </div>

                        <div className="space-y-1.5 sm:col-span-2">
                            <Label htmlFor="class-display">Nama tampilan (opsional)</Label>
                            <Input
                                id="class-display"
                                value={form.data.display_name}
                                onChange={(event) => form.setData('display_name', event.target.value)}
                                placeholder="Otomatis dari jenjang + section"
                            />
                            {form.errors.display_name && (
                                <p className="text-sm text-red-500">{form.errors.display_name}</p>
                            )}
                        </div>
                    </div>

                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            Tambah kelas
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
