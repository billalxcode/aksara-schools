import {
    BanknoteUndoIcon,
    CalendarIcon,
    ChatIcon,
    GearIcon,
    PieChartIcon,
    LayerIcon,
    LayoutGridIcon,
    TaskIcon,
    UserCircleIcon,
    UsersIcon,
} from '@/icons';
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
        icon: <TaskIcon className="size-6" />,
        key: 'academics',
        label: 'Akademik',
        subItems: [
            { key: 'assessments', label: 'Asesmen & Nilai', path: '/school/assessments' },
            { key: 'reportCards', label: 'Rapor', path: '/school/report-cards' },
            { key: 'transcripts', label: 'Transkrip', path: '/school/transcripts' },
        ],
    },
    {
        icon: <BanknoteUndoIcon className="size-6" />,
        key: 'finance',
        label: 'Keuangan',
        subItems: [
            { key: 'invoices', label: 'Tagihan', path: '/school/invoices' },
            { key: 'payments', label: 'Pembayaran', path: '/school/payments' },
            { key: 'scholarships', label: 'Beasiswa', path: '/school/scholarships' },
            { key: 'payroll', label: 'Payroll', path: '/school/payroll' },
            { key: 'expenses', label: 'Pengeluaran', path: '/school/expenses' },
            { key: 'accounting', label: 'Akuntansi', path: '/school/accounting' },
        ],
    },
    {
        icon: <ChatIcon className="size-6" />,
        key: 'communication',
        label: 'Komunikasi',
        subItems: [
            { key: 'announcements', label: 'Pengumuman', path: '/school/announcements' },
            { key: 'messages', label: 'Pesan', path: '/school/messages' },
            { key: 'events', label: 'Event', path: '/school/events' },
            { key: 'meetings', label: 'Pertemuan', path: '/school/meetings' },
        ],
    },
    {
        icon: <GearIcon className="size-6" />,
        key: 'settings',
        label: 'Pengaturan Sekolah',
        path: '/school/settings',
    },
    {
        icon: <PieChartIcon className="size-6" />,
        key: 'reports',
        label: 'Laporan',
        path: '/school/reports',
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
