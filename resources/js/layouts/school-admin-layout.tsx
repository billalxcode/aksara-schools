import AppLayout from '@/components/layout/app-layout';
import type { ReactNode } from 'react';

/**
 * Every dashboard page renders through TailAdmin's own AppLayout.
 */
export default function SchoolAdminLayout({ children }: { children: ReactNode }) {
    return <AppLayout>{children}</AppLayout>;
}
