import type { ReactNode } from 'react';

import { PortalHeader } from '@/components/layout/portal/header';
import { PortalSidebar } from '@/components/layout/portal/sidebar';
import type { PortalMenuItem } from '@/components/layout/portal/types';
import { SidebarInset, SidebarProvider } from '@/components/ui/sidebar';

interface Props {
    menu: PortalMenuItem[];
    roleLabel: string;
    children: ReactNode;
}

export default function PortalLayout({ menu, roleLabel, children }: Props) {
    return (
        <SidebarProvider>
            <PortalSidebar menu={menu} />
            <SidebarInset>
                <PortalHeader menu={menu} roleLabel={roleLabel} />
                <main className="mx-auto w-full max-w-(--breakpoint-2xl) p-4 md:p-6">{children}</main>
            </SidebarInset>
        </SidebarProvider>
    );
}
