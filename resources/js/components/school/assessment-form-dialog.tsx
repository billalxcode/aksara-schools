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
import type { CategoryOption, PersonOption, SubjectOption, TermOption } from '@/types/school';

interface Props {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    classes: PersonOption[];
    subjects: SubjectOption[];
    teachers: PersonOption[];
    terms: TermOption[];
    categories: CategoryOption[];
    defaultClassId: number;
}

const selectClass =
    'h-10 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

const typeOptions = [
    { value: 'formative', label: 'Formatif' },
    { value: 'summative', label: 'Sumatif' },
    { value: 'quiz', label: 'Kuis' },
    { value: 'midterm', label: 'UTS' },
    { value: 'final', label: 'UAS' },
    { value: 'practical', label: 'Praktik' },
    { value: 'project', label: 'Proyek' },
    { value: 'remedial', label: 'Remedial' },
    { value: 'makeup', label: 'Susulan' },
    { value: 'custom', label: 'Kustom' },
];

export function AssessmentFormDialog({
    open,
    onOpenChange,
    classes,
    subjects,
    teachers,
    terms,
    categories,
    defaultClassId,
}: Props) {
    const form = useForm({
        class_id: defaultClassId ? String(defaultClassId) : classes[0] ? String(classes[0].id) : '',
        subject_id: subjects[0] ? String(subjects[0].id) : '',
        teacher_id: teachers[0] ? String(teachers[0].id) : '',
        term_id: terms[0] ? String(terms[0].id) : '',
        category_id: '',
        title: '',
        type: 'formative',
        max_score: '100',
    });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/school/assessments', {
            preserveScroll: true,
            onSuccess: () => {
                onOpenChange(false);
                form.reset('title');
            },
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-w-lg">
                <DialogHeader>
                    <DialogTitle>Tambah asesmen</DialogTitle>
                    <DialogDescription>
                        Asesmen baru dimulai sebagai draft dan harus diterbitkan sebelum dinilai.
                    </DialogDescription>
                </DialogHeader>

                <form onSubmit={submit} className="space-y-4">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div className="space-y-1.5 sm:col-span-2">
                            <Label htmlFor="assessment-title">Judul</Label>
                            <Input
                                id="assessment-title"
                                value={form.data.title}
                                onChange={(event) => form.setData('title', event.target.value)}
                                placeholder="Ulangan harian 1"
                            />
                            {form.errors.title && <p className="text-sm text-red-500">{form.errors.title}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="assessment-class">Kelas</Label>
                            <select
                                id="assessment-class"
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
                            <Label htmlFor="assessment-subject">Mapel</Label>
                            <select
                                id="assessment-subject"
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
                            <Label htmlFor="assessment-teacher">Guru</Label>
                            <select
                                id="assessment-teacher"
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
                            <Label htmlFor="assessment-term">Semester</Label>
                            <select
                                id="assessment-term"
                                className={selectClass}
                                value={form.data.term_id}
                                onChange={(event) => form.setData('term_id', event.target.value)}
                            >
                                <option value="">Tanpa semester</option>
                                {terms.map((option) => (
                                    <option key={option.id} value={option.id}>
                                        {option.name} ({option.sequence})
                                    </option>
                                ))}
                            </select>
                            {form.errors.term_id && <p className="text-sm text-red-500">{form.errors.term_id}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="assessment-category">Kategori</Label>
                            <select
                                id="assessment-category"
                                className={selectClass}
                                value={form.data.category_id}
                                onChange={(event) => form.setData('category_id', event.target.value)}
                            >
                                <option value="">Tanpa kategori</option>
                                {categories.map((option) => (
                                    <option key={option.id} value={option.id}>
                                        {option.name}
                                    </option>
                                ))}
                            </select>
                            {form.errors.category_id && (
                                <p className="text-sm text-red-500">{form.errors.category_id}</p>
                            )}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="assessment-type">Tipe</Label>
                            <select
                                id="assessment-type"
                                className={selectClass}
                                value={form.data.type}
                                onChange={(event) => form.setData('type', event.target.value)}
                            >
                                {typeOptions.map((option) => (
                                    <option key={option.value} value={option.value}>
                                        {option.label}
                                    </option>
                                ))}
                            </select>
                            {form.errors.type && <p className="text-sm text-red-500">{form.errors.type}</p>}
                        </div>

                        <div className="space-y-1.5">
                            <Label htmlFor="assessment-max">Skor maksimum</Label>
                            <Input
                                id="assessment-max"
                                type="number"
                                min={1}
                                value={form.data.max_score}
                                onChange={(event) => form.setData('max_score', event.target.value)}
                            />
                            {form.errors.max_score && <p className="text-sm text-red-500">{form.errors.max_score}</p>}
                        </div>
                    </div>

                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            Tambah asesmen
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
