import type { ReactNode } from 'react';

import { schoolAdminMenu } from '@/components/layout/portal/menus';
import PortalLayout from '@/layouts/portal-layout';

export default function SchoolAdminLayout({ children }: { children: ReactNode }) {
    return (
        <PortalLayout menu={schoolAdminMenu} roleLabel="School Admin">
            {children}
        </PortalLayout>
    );
}
