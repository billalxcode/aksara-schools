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
import type { PortalMenuItem } from './types';

export const schoolAdminMenu: PortalMenuItem[] = [
    { key: 'dashboard', label: 'Dashboard', icon: LayoutGridIcon, path: '/school' },
    { key: 'students', label: 'Siswa', icon: UserCircleIcon, path: '/school/students' },
    { key: 'people', label: 'Guru & Staff', icon: UsersIcon, path: '/school/teachers', aliases: ['/school/staff'] },
    {
        key: 'classes',
        label: 'Kelas & Mapel',
        icon: LayerIcon,
        path: '/school/classes',
        aliases: ['/school/subjects'],
    },
    { key: 'schedule', label: 'Jadwal', icon: CalendarIcon, path: '/school/schedule' },
    {
        key: 'academics',
        label: 'Akademik',
        icon: TaskIcon,
        path: '/school/assessments',
        aliases: ['/school/report-cards', '/school/transcripts'],
    },
    {
        key: 'finance',
        label: 'Keuangan',
        icon: BanknoteUndoIcon,
        path: '/school/invoices',
        aliases: [
            '/school/payments',
            '/school/scholarships',
            '/school/payroll',
            '/school/expenses',
            '/school/accounting',
        ],
    },
    {
        key: 'communication',
        label: 'Komunikasi',
        icon: ChatIcon,
        path: '/school/announcements',
        aliases: ['/school/messages', '/school/events', '/school/meetings'],
    },
    { key: 'settings', label: 'Pengaturan Sekolah', icon: GearIcon, path: '/school/settings' },
    { key: 'reports', label: 'Laporan', icon: PieChartIcon, path: '/school/reports' },
];

export const teacherMenu: PortalMenuItem[] = [
    { key: 'dashboard', label: 'Dashboard', icon: LayoutGridIcon, path: '/teacher' },
    { key: 'classes', label: 'Kelas Saya', icon: UsersIcon, path: '/teacher/classes' },
    { key: 'schedule', label: 'Jadwal', icon: CalendarIcon, disabled: true },
    { key: 'attendance', label: 'Absensi', icon: TaskIcon, path: '/teacher/attendance' },
    { key: 'assignments', label: 'Tugas', icon: TaskIcon, path: '/teacher/assignments' },
    { key: 'assessments', label: 'Penilaian', icon: TaskIcon, path: '/teacher/assessments' },
    { key: 'reportCards', label: 'Rapor', icon: TaskIcon, disabled: true },
    { key: 'leave', label: 'Cuti & Izin', icon: CalendarIcon, disabled: true },
    { key: 'substitutes', label: 'Guru Pengganti', icon: UsersIcon, disabled: true },
    { key: 'messages', label: 'Pesan & Pengumuman', icon: ChatIcon, disabled: true },
    { key: 'profile', label: 'Profil', icon: UserCircleIcon, disabled: true },
];
