import { LayoutGridIcon, UserCircleIcon, UsersIcon } from '@/icons';
import type { NavItem } from './types';

export const navItems: NavItem[] = [
    {
        icon: <LayoutGridIcon className="size-6" />,
        key: 'dashboard',
        path: '/school',
    },
    {
        icon: <UserCircleIcon className="size-6" />,
        key: 'students',
        path: '/school/students',
    },
    {
        icon: <UsersIcon className="size-6" />,
        key: 'people',
        subItems: [
            { key: 'teachers', path: '/school/teachers' },
            { key: 'staff', path: '/school/staff' },
        ],
    },
];

export const supportItems: NavItem[] = [];

export const othersItems: NavItem[] = [];
