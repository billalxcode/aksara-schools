import { CalendarIcon, LayerIcon, LayoutGridIcon, UserCircleIcon, UsersIcon } from '@/icons';
import type { NavItem } from './types';

export const navItems: NavItem[] = [
    {
        icon: <LayoutGridIcon className="size-6" />,
        key: 'dashboard',
        label: 'Dashboard',
        path: '/school',
    },
    {
        icon: <UserCircleIcon className="size-6" />,
        key: 'students',
        label: 'Siswa',
        path: '/school/students',
    },
    {
        icon: <LayerIcon className="size-6" />,
        key: 'classes',
        label: 'Kelas & Mapel',
        subItems: [
            { key: 'classesList', label: 'Kelas', path: '/school/classes' },
            { key: 'subjects', label: 'Mapel', path: '/school/subjects' },
        ],
    },
    {
        icon: <CalendarIcon className="size-6" />,
        key: 'schedule',
        label: 'Jadwal',
        path: '/school/schedule',
    },
    {
        icon: <UsersIcon className="size-6" />,
        key: 'people',
        label: 'Guru & Staff',
        subItems: [
            { key: 'teachers', label: 'Guru', path: '/school/teachers' },
            { key: 'staff', label: 'Staff', path: '/school/staff' },
        ],
    },
];

export const supportItems: NavItem[] = [];

export const othersItems: NavItem[] = [];
