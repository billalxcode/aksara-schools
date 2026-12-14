import type { BadgeProps } from '@/components/ui/badge';

type BadgeColor = NonNullable<BadgeProps['color']>;

export const employmentTypeLabel = (value: string) =>
    ({
        permanent: 'Tetap',
        temporary: 'Sementara',
        contract: 'Kontrak',
        honorary: 'Honorer',
        intern: 'Magang',
        retired: 'Purna',
        part_time: 'Paruh waktu',
        volunteer: 'Relawan',
    })[value] ?? value;

export const employmentStatusLabel = (value: string) =>
    ({
        active: 'Aktif',
        inactive: 'Nonaktif',
        suspended: 'Suspensi',
        on_leave: 'Cuti',
        resigned: 'Resign',
        retired: 'Purna',
        archived: 'Arsip',
    })[value] ?? value;

const statusColors: Record<string, BadgeColor> = {
    active: 'success',
    inactive: 'gray',
    suspended: 'error',
    on_leave: 'warning',
    resigned: 'gray',
    retired: 'gray',
    archived: 'gray',
};

export const employmentStatusColor = (value: string): BadgeColor => statusColors[value] ?? 'gray';
