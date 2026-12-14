import { Link } from '@inertiajs/react';

import { cn } from '@/utils';

const tabs = [
    { key: 'teachers', label: 'Guru', href: '/school/teachers' },
    { key: 'staff', label: 'Staff', href: '/school/staff' },
] as const;

export function PeopleTabs({ active }: { active: 'teachers' | 'staff' }) {
    return (
        <div className="flex w-fit gap-1 rounded-lg bg-gray-100 p-1">
            {tabs.map((tab) => (
                <Link
                    key={tab.key}
                    href={tab.href}
                    className={cn(
                        'rounded-md px-3 py-1.5 text-sm font-medium',
                        tab.key === active
                            ? 'bg-white text-gray-800 shadow-theme-xs'
                            : 'text-gray-500 hover:text-gray-700',
                    )}
                >
                    {tab.label}
                </Link>
            ))}
        </div>
    );
}
