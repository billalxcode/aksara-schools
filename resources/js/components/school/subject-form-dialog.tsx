import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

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
import type { DepartmentOption, GradeOption, TrackOption } from '@/types/school';
import { subjectTypeLabel } from '@/utils/subject';

interface Props {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    grades: GradeOption[];
    tracks: TrackOption[];
    departments: DepartmentOption[];
    typeOptions: string[];
}

const selectClass =
    'h-10 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

export function SubjectFormDialog({ open, onOpenChange, grades, tracks, departments, typeOptions }: Props) {
    const form = useForm({
        code: '',
        name: '',
        short_name: '',
        description: '',
        type: 'core',
        weekly_periods: '2',
        room_type: '',
        department_id: '',
        track_id: '',
        grade_level_ids: [] as number[],
        requires_double_period: false,
        requires_lab: false,
    });

    const toggleGrade = (id: number) => {
        const selected = form.data.grade_level_ids.includes(id)
            ? form.data.grade_level_ids.filter((value) => value !== id)
            : [...form.data.grade_level_ids, id];
        form.setData('grade_level_ids', selected);
    };

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/school/subjects', {
            preserveScroll: true,
            onSuccess: () => {
                onOpenChange(false);
                form.reset();
            },
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-h-[90vh] max-w-2xl overflow-y-auto">
                <DialogHeader>
                    <DialogTitle>Tambah mapel</DialogTitle>
                    <DialogDescription>Mata pelajaran beserta jenjang yang memakainya.</DialogDescription>
                </DialogHeader>

                <form onSubmit={submit} className="space-y-4">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div className="space-y-1.5">
                            <Label htmlFor="subject-code">Kode</Label>
                            <Input
                                id="subject-code"
                                value={form.data.code}
                                onChange={(event) => form.setData('code', event.target.value)}
                                placeholder="MTK-7"
                            />
                            {form.errors.code && <p className="text-sm text-red-500">{form.errors.code}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="subject-name">Nama</Label>
                            <Input
                                id="subject-name"
                                value={form.data.name}
                                onChange={(event) => form.setData('name', event.target.value)}
                                placeholder="Matematika"
                            />
                            {form.errors.name && <p className="text-sm text-red-500">{form.errors.name}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="subject-short">Nama pendek</Label>
                            <Input
                                id="subject-short"
                                value={form.data.short_name}
                                onChange={(event) => form.setData('short_name', event.target.value)}
                                placeholder="MTK"
                            />
                            {form.errors.short_name && <p className="text-sm text-red-500">{form.errors.short_name}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="subject-type">Tipe</Label>
                            <select
                                id="subject-type"
                                className={selectClass}
                                value={form.data.type}
                                onChange={(event) => form.setData('type', event.target.value)}
                            >
                                {typeOptions.map((type) => (
                                    <option key={type} value={type}>
                                        {subjectTypeLabel(type)}
                                    </option>
                                ))}
                            </select>
                            {form.errors.type && <p className="text-sm text-red-500">{form.errors.type}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="subject-periods">Jam per minggu</Label>
                            <Input
                                id="subject-periods"
                                type="number"
                                min={1}
                                max={40}
                                value={form.data.weekly_periods}
                                onChange={(event) => form.setData('weekly_periods', event.target.value)}
                            />
                            {form.errors.weekly_periods && (
                                <p className="text-sm text-red-500">{form.errors.weekly_periods}</p>
                            )}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="subject-room">Tipe ruangan</Label>
                            <Input
                                id="subject-room"
                                value={form.data.room_type}
                                onChange={(event) => form.setData('room_type', event.target.value)}
                                placeholder="lab / classroom"
                            />
                            {form.errors.room_type && <p className="text-sm text-red-500">{form.errors.room_type}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="subject-department">Departemen</Label>
                            <select
                                id="subject-department"
                                className={selectClass}
                                value={form.data.department_id}
                                onChange={(event) => form.setData('department_id', event.target.value)}
                            >
                                <option value="">Tanpa departemen</option>
                                {departments.map((option) => (
                                    <option key={option.id} value={option.id}>
                                        {option.name}
                                    </option>
                                ))}
                            </select>
                            {form.errors.department_id && (
                                <p className="text-sm text-red-500">{form.errors.department_id}</p>
                            )}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="subject-track">Track (opsional)</Label>
                            <select
                                id="subject-track"
                                className={selectClass}
                                value={form.data.track_id}
                                onChange={(event) => form.setData('track_id', event.target.value)}
                            >
                                <option value="">Semua track</option>
                                {tracks.map((option) => (
                                    <option key={option.id} value={option.id}>
                                        {option.name}
                                    </option>
                                ))}
                            </select>
                            {form.errors.track_id && <p className="text-sm text-red-500">{form.errors.track_id}</p>}
                        </div>

                        <div className="space-y-1.5 sm:col-span-2">
                            <Label htmlFor="subject-description">Deskripsi</Label>
                            <textarea
                                id="subject-description"
                                className="min-h-20 w-full rounded-[10px] border border-gray-300 bg-white px-3 py-2 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20"
                                value={form.data.description}
                                onChange={(event) => form.setData('description', event.target.value)}
                            />
                            {form.errors.description && (
                                <p className="text-sm text-red-500">{form.errors.description}</p>
                            )}
                        </div>
                    </div>

                    <div>
                        <Label>Jenjang</Label>
                        <div className="mt-2 flex flex-wrap gap-2">
                            {grades.map((grade) => (
                                <label
                                    key={grade.id}
                                    className="flex cursor-pointer items-center gap-2 rounded-lg border border-gray-200 px-3 py-2 text-sm text-gray-700"
                                >
                                    <Checkbox
                                        checked={form.data.grade_level_ids.includes(grade.id)}
                                        onCheckedChange={() => toggleGrade(grade.id)}
                                    />
                                    {grade.name}
                                </label>
                            ))}
                        </div>
                        {form.errors.grade_level_ids && (
                            <p className="mt-1 text-sm text-red-500">{form.errors.grade_level_ids}</p>
                        )}
                    </div>

                    <div className="flex flex-wrap gap-4">
                        <label className="flex items-center gap-2 text-sm text-gray-700">
                            <Checkbox
                                checked={form.data.requires_double_period}
                                onCheckedChange={(checked) => form.setData('requires_double_period', checked === true)}
                            />
                            Butuh double period
                        </label>
                        <label className="flex items-center gap-2 text-sm text-gray-700">
                            <Checkbox
                                checked={form.data.requires_lab}
                                onCheckedChange={(checked) => form.setData('requires_lab', checked === true)}
                            />
                            Butuh laboratorium
                        </label>
                    </div>

                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            Tambah mapel
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
