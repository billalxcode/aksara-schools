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
import type { SubmissionRow } from '@/types/school';

const selectClass =
    'h-10 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20';

const localDateTime = (offsetMinutes = 0) => {
    const value = new Date(Date.now() + offsetMinutes * 60000);
    const pad = (part: number) => String(part).padStart(2, '0');

    return `${value.getFullYear()}-${pad(value.getMonth() + 1)}-${pad(value.getDate())}T${pad(value.getHours())}:${pad(value.getMinutes())}`;
};

export function AssignmentFormDialog({
    open,
    onOpenChange,
    classes,
    subjects,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    classes: { id: number; name: string }[];
    subjects: { id: number; name: string }[];
}) {
    const form = useForm({
        class_id: classes[0] ? String(classes[0].id) : '',
        subject_id: subjects[0] ? String(subjects[0].id) : '',
        title: '',
        instructions: '',
        due_at: localDateTime(24 * 60),
        max_score: '100',
    });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/teacher/assignments', {
            preserveScroll: true,
            onSuccess: () => {
                onOpenChange(false);
                form.reset('title', 'instructions');
            },
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-w-lg">
                <DialogHeader>
                    <DialogTitle>Buat tugas</DialogTitle>
                    <DialogDescription>
                        Tugas dimulai sebagai draft dan harus diterbitkan sebelum siswa dapat mengumpulkan.
                    </DialogDescription>
                </DialogHeader>
                <form onSubmit={submit} className="space-y-4">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div className="space-y-1.5">
                            <Label htmlFor="assignment-class">Kelas</Label>
                            <select
                                id="assignment-class"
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
                            <Label htmlFor="assignment-subject">Mapel</Label>
                            <select
                                id="assignment-subject"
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
                        <div className="space-y-1.5 sm:col-span-2">
                            <Label htmlFor="assignment-title">Judul</Label>
                            <Input
                                id="assignment-title"
                                value={form.data.title}
                                onChange={(event) => form.setData('title', event.target.value)}
                            />
                            {form.errors.title && <p className="text-sm text-red-500">{form.errors.title}</p>}
                        </div>
                        <div className="space-y-1.5 sm:col-span-2">
                            <Label htmlFor="assignment-instructions">Instruksi</Label>
                            <textarea
                                id="assignment-instructions"
                                className="min-h-24 w-full rounded-[10px] border border-gray-300 bg-white px-3 py-2 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20"
                                value={form.data.instructions}
                                onChange={(event) => form.setData('instructions', event.target.value)}
                            />
                            {form.errors.instructions && (
                                <p className="text-sm text-red-500">{form.errors.instructions}</p>
                            )}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="assignment-due">Batas pengumpulan</Label>
                            <Input
                                id="assignment-due"
                                type="datetime-local"
                                value={form.data.due_at}
                                onChange={(event) => form.setData('due_at', event.target.value)}
                            />
                            {form.errors.due_at && <p className="text-sm text-red-500">{form.errors.due_at}</p>}
                        </div>
                        <div className="space-y-1.5">
                            <Label htmlFor="assignment-max">Skor maksimum</Label>
                            <Input
                                id="assignment-max"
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
                            Simpan tugas
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}

export function GradeSubmissionDialog({
    open,
    onOpenChange,
    assignmentId,
    submission,
    maxScore,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    assignmentId: number;
    submission: SubmissionRow | null;
    maxScore: string;
}) {
    const form = useForm({ score: submission?.score ?? '', feedback: submission?.feedback ?? '' });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        if (!submission) {
            return;
        }
        form.post(`/teacher/assignments/${assignmentId}/submissions/${submission.id}/grade`, {
            preserveScroll: true,
            onSuccess: () => onOpenChange(false),
        });
    };

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-w-md">
                <DialogHeader>
                    <DialogTitle>Nilai submission</DialogTitle>
                    <DialogDescription>
                        {submission?.student ?? 'Siswa'} · skor maksimum {maxScore || '-'}
                    </DialogDescription>
                </DialogHeader>
                <form onSubmit={submit} className="space-y-4">
                    <div className="space-y-1.5">
                        <Label htmlFor="grade-score">Skor</Label>
                        <Input
                            id="grade-score"
                            type="number"
                            min={0}
                            value={form.data.score}
                            onChange={(event) => form.setData('score', event.target.value)}
                        />
                        {form.errors.score && <p className="text-sm text-red-500">{form.errors.score}</p>}
                    </div>
                    <div className="space-y-1.5">
                        <Label htmlFor="grade-feedback">Feedback</Label>
                        <textarea
                            id="grade-feedback"
                            className="min-h-20 w-full rounded-[10px] border border-gray-300 bg-white px-3 py-2 text-sm text-gray-800 outline-none focus:border-brand-500 focus:ring-3 focus:ring-brand-500/20"
                            value={form.data.feedback}
                            onChange={(event) => form.setData('feedback', event.target.value)}
                        />
                        {form.errors.feedback && <p className="text-sm text-red-500">{form.errors.feedback}</p>}
                    </div>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                            Batal
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            Simpan nilai
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    );
}
