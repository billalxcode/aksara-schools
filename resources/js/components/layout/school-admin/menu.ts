import type { ComponentType, SVGProps } from 'react';

import {
    BanknoteUndoIcon,
    CalendarIcon,
    ChatIcon,
    GearIcon,
    LayerIcon,
    LayoutGridIcon,
    PieChartIcon,
    TaskIcon,
    UserCircleIcon,
    UsersIcon,
} from '@/icons';

export interface MenuItem {
    key: string;
    label: string;
    icon: ComponentType<SVGProps<SVGSVGElement>>;
    path?: string;
    aliases?: string[];
    disabled?: boolean;
}

export const menu: MenuItem[] = [
    { key: 'dashboard', label: 'Dashboard', icon: LayoutGridIcon, path: '/school' },
    { key: 'students', label: 'Siswa', icon: UserCircleIcon, disabled: true },
    { key: 'people', label: 'Guru & Staff', icon: UsersIcon, path: '/school/teachers', aliases: ['/school/staff'] },
    { key: 'classes', label: 'Kelas & Mapel', icon: LayerIcon, disabled: true },
    { key: 'schedule', label: 'Jadwal', icon: CalendarIcon, disabled: true },
    { key: 'academics', label: 'Akademik', icon: TaskIcon, disabled: true },
    { key: 'finance', label: 'Keuangan', icon: BanknoteUndoIcon, disabled: true },
    { key: 'communication', label: 'Komunikasi', icon: ChatIcon, disabled: true },
    { key: 'settings', label: 'Pengaturan Sekolah', icon: GearIcon, disabled: true },
    { key: 'reports', label: 'Laporan', icon: PieChartIcon, disabled: true },
];

export function menuLabel(pathname: string): string {
    const active = menu.find((item) => item.path === pathname || item.aliases?.includes(pathname));

    return active?.label ?? 'School Admin';
}
