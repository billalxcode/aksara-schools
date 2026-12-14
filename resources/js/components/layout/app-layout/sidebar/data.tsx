import { LayoutGridIcon, UserCircleIcon, UsersIcon } from '@/icons';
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
