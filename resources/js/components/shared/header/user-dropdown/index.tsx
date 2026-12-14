import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown';
import { ChevronDownIcon, InfoCircleIcon, LogOutIcon, UserCircleIcon } from '@/icons';
import type { SharedProps } from '@/types/app';
import { getInitials } from '@/utils';
import { cn } from '@/utils';
import { Link } from '@/utils/router-shim';

export default function UserDropdown() {
    const [isOpen, setIsOpen] = useState(false);
    const { props } = usePage<SharedProps>();
    const user = props.auth?.user;

    return (
        <DropdownMenu open={isOpen} onOpenChange={setIsOpen}>
            <DropdownMenuTrigger className="dropdown-toggle flex items-center text-gray-700 dark:text-gray-400">
                <span className="me-3 flex h-11 w-11 items-center justify-center rounded-lg bg-brand-50 text-sm font-semibold text-brand-600 dark:bg-brand-500/15 dark:text-brand-400">
                    {getInitials(user?.name ?? 'Aksara')}
                </span>

                <span className="me-1 block text-sm font-medium">{user?.name ?? 'Pengguna'}</span>

                <ChevronDownIcon
                    className={cn(
                        'size-5 text-gray-500 duration-200 dark:text-gray-400',
                        isOpen ? 'rotate-180' : 'rotate-0',
                    )}
                />
            </DropdownMenuTrigger>

            <DropdownMenuContent align="end" sideOffset={12} className="w-65 p-3">
                <div className="px-3 py-2">
                    <span className="block text-sm font-medium text-gray-700 dark:text-gray-400">
                        {user?.name ?? 'Pengguna'}
                    </span>
                    <span className="mt-0.5 block text-xs text-gray-500 dark:text-gray-400">{user?.email ?? ''}</span>
                </div>

                <DropdownMenuSeparator />

                <DropdownMenuItem render={<Link to="/account/school" />}>
                    <UserCircleIcon className="size-6" />
                    Profil sekolah
                </DropdownMenuItem>

                <DropdownMenuItem render={<Link to="/account/school" />}>
                    <InfoCircleIcon className="size-6" />
                    Bantuan
                </DropdownMenuItem>

                <DropdownMenuSeparator />

                <DropdownMenuItem variant="destructive" onClick={() => router.post('/logout')}>
                    <LogOutIcon className="size-6" />
                    Keluar
                </DropdownMenuItem>
            </DropdownMenuContent>
        </DropdownMenu>
    );
}
