import type { BadgeProps } from '@/components/ui/badge';

type BadgeColor = NonNullable<BadgeProps['color']>;

const labels: Record<string, string> = {
    core: 'Inti',
    elective: 'Pilihan',
    track: 'Jurusan',
    religious: 'Keagamaan',
    remedial: 'Remedial',
    enrichment: 'Pengayaan',
    extracurricular: 'Ekstrakurikuler',
    practice: 'Praktik',
    custom: 'Kustom',
};

const colors: Record<string, BadgeColor> = {
    core: 'primary',
    elective: 'info',
    track: 'success',
    religious: 'warning',
    remedial: 'error',
    enrichment: 'gray',
    extracurricular: 'gray',
    practice: 'gray',
    custom: 'gray',
};

export const subjectTypeLabel = (value: string) => labels[value] ?? value;

export const subjectTypeColor = (value: string): BadgeColor => colors[value] ?? 'gray';
