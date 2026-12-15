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

const selectClass =
    'h-10 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

const typeLabel = (value: string) =>
    ({
        formative: 'Formatif',
        summative: 'Sumatif',
        quiz: 'Kuis',
        midterm: 'UTS',
        final: 'UAS',
        practical: 'Praktik',
        project: 'Proyek',
        remedial: 'Remedial',
        makeup: 'Susulan',
        custom: 'Kustom',
    })[value] ?? value;

interface Props {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    classes: { id: number; name: string }[];
    subjects: { id: number; name: string }[];
    terms: { id: number; name: string; sequence: number }[];
    categories: { id: number; name: string }[];
    typeOptions: string[];
}

export function TeacherAssessmentDialog({
    open,
    onOpenChange,
    classes,
    subjects,
    terms,
    categories,
    typeOptions,
}: Props) {
    const form = useForm({
        class_id: classes[0] ? String(classes[0].id) : '',
        subject_id: subjects[0] ? String(subjects[0].id) : '',
        term_id: terms[0] ? String(terms[0].id) : '',
        category_id: '',
        title: '',
        type: 'formative',
        max_score: '100',
    });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/teacher/assessments', {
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
                    <DialogTitle>Buat asesmen</DialogTitle>
                    <DialogDescription>
                        Asesmen dimulai sebagai draft dan harus diterbitkan sebelum dinilai.
                    </DialogDescription>
                </DialogHeader>
                <form onSubmit={submit} className="space-y-4">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div className="space-y-1.5">
                            <Label htmlFor="ta-class">Kelas</Label>
                            <select
                                id="ta-class"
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
                            <Label htmlFor="ta-subject">Mapel</Label>
                            <select
                                id="ta-subject"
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
                            <Label htmlFor="ta-term">Semester</Label>
                            <select
                                id="ta-term"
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
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="ta-category">Kategori</Label>
                            <select
                                id="ta-category"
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
                        </div>
                        <div className="space-y-1.5 sm:col-span-2">
                            <Label htmlFor="ta-title">Judul</Label>
                            <Input
                                id="ta-title"
                                value={form.data.title}
                                onChange={(event) => form.setData('title', event.target.value)}
                            />
                            {form.errors.title && <p className="text-sm text-red-500">{form.errors.title}</p>}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="ta-type">Tipe</Label>
                            <select
                                id="ta-type"
                                className={selectClass}
                                value={form.data.type}
                                onChange={(event) => form.setData('type', event.target.value)}
                            >
                                {typeOptions.map((option) => (
                                    <option key={option} value={option}>
                                        {typeLabel(option)}
                                    </option>
                                ))}
                            </select>
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="ta-max">Skor maksimum</Label>
                            <Input
                                id="ta-max"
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
                            Simpan asesmen
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
