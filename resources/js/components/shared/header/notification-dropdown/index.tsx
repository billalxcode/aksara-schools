import { Button } from '@/components/ui/button';
import { DropdownMenu, DropdownMenuContent, DropdownMenuTrigger } from '@/components/ui/dropdown';
import { BellIcon } from '@/icons';
import { useState } from 'react';

export default function NotificationDropdown() {
    const [isOpen, setIsOpen] = useState(false);

    return (
        <DropdownMenu open={isOpen} onOpenChange={setIsOpen}>
            <DropdownMenuTrigger
                render={
                    <Button variant="outline" size="icon-lg" className="relative" aria-label="Notifikasi">
                        <BellIcon className="size-auto!" />
                    </Button>
                }
            />

            <DropdownMenuContent align="end" sideOffset={12} className="w-80 p-4">
                <h5 className="text-title-sm font-semibold text-gray-800 dark:text-gray-200">Notifikasi</h5>
                <p className="mt-3 text-sm text-gray-500 dark:text-gray-400">Belum ada notifikasi.</p>
            </DropdownMenuContent>
        </DropdownMenu>
    );
}
