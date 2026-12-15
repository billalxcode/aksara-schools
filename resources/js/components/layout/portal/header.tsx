import { Link, router, usePage } from '@inertiajs/react';

import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import { Button } from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown';
import { SidebarTrigger } from '@/components/ui/sidebar';
import { BellIcon, InfoCircleIcon, LogOutIcon, UserCircleIcon } from '@/icons';
import type { SharedProps } from '@/types/app';
import { menuLabel, type PortalMenuItem } from './types';

function initials(name: string) {
    return name
        .split(' ')
        .map((part) => part[0])
        .slice(0, 2)
        .join('')
        .toUpperCase();
}

export function PortalHeader({ menu, roleLabel }: { menu: PortalMenuItem[]; roleLabel: string }) {
    const { url, props } = usePage<SharedProps>();
    const pathname = url.split('?')[0];
    const user = props.auth?.user;
    const role = props.access?.role?.name ?? 'Anggota sekolah';

    return (
        <header className="sticky top-0 z-40 flex h-16 items-center justify-between gap-3 border-b border-gray-200 bg-white px-4 md:px-6">
            <div className="flex min-w-0 items-center gap-3">
                <SidebarTrigger />
                <div className="min-w-0">
                    <p className="truncate text-xs text-gray-500">{roleLabel}</p>
                    <h1 className="truncate text-sm font-semibold text-gray-800">{menuLabel(pathname, menu)}</h1>
                </div>
            </div>

            <div className="flex items-center gap-1">
                <DropdownMenu>
                    <DropdownMenuTrigger render={<Button variant="ghost" size="icon" aria-label="Bantuan" />}>
                        <InfoCircleIcon className="size-5" />
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end" className="w-72">
                        <DropdownMenuLabel>Butuh bantuan?</DropdownMenuLabel>
                        <div className="px-2 pb-2 text-xs text-gray-500">
                            Hubungi admin sekolah atau gunakan menu Pengaturan Sekolah untuk panduan.
                        </div>
                    </DropdownMenuContent>
                </DropdownMenu>

                <DropdownMenu>
                    <DropdownMenuTrigger render={<Button variant="ghost" size="icon" aria-label="Notifikasi" />}>
                        <BellIcon className="size-5" />
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end" className="w-72">
                        <DropdownMenuLabel>Notifikasi</DropdownMenuLabel>
                        <div className="px-2 pb-2 text-xs text-gray-500">Belum ada notifikasi.</div>
                    </DropdownMenuContent>
                </DropdownMenu>

                <DropdownMenu>
                    <DropdownMenuTrigger render={<Button variant="ghost" className="h-9 gap-2 px-2" />}>
                        <Avatar className="size-7">
                            <AvatarFallback>{user ? initials(user.name) : 'AK'}</AvatarFallback>
                        </Avatar>
                        <span className="hidden text-sm font-medium sm:inline">{user?.name ?? 'Pengguna'}</span>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end" className="w-56">
                        <DropdownMenuLabel>
                            <span className="block text-sm font-medium">{user?.name ?? 'Pengguna'}</span>
                            <span className="block text-xs font-normal text-gray-500">{role}</span>
                        </DropdownMenuLabel>
                        <DropdownMenuSeparator />
                        <DropdownMenuItem render={<Link href="/account/school" />}>
                            <UserCircleIcon className="size-4" />
                            Profil sekolah
                        </DropdownMenuItem>
                        <DropdownMenuSeparator />
                        <DropdownMenuItem render={<button type="button" onClick={() => router.post('/logout')} />}>
                            <LogOutIcon className="size-4" />
                            Keluar
                        </DropdownMenuItem>
                    </DropdownMenuContent>
                </DropdownMenu>
            </div>
        </header>
    );
}
