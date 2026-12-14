import type { ReactNode } from 'react';

import { SidebarInset, SidebarProvider } from '@/components/ui/sidebar';

import { SchoolAdminHeader } from '@/components/layout/school-admin/header';
import { SchoolAdminSidebar } from '@/components/layout/school-admin/sidebar';

export default function SchoolAdminLayout({ children }: { children: ReactNode }) {
    return (
        <SidebarProvider>
            <SchoolAdminSidebar />
            <SidebarInset>
                <SchoolAdminHeader />
                <main className="mx-auto w-full max-w-(--breakpoint-2xl) p-4 md:p-6">{children}</main>
            </SidebarInset>
        </SidebarProvider>
    );
}
