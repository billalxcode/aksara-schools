import type { ReactNode } from 'react';

import { teacherMenu } from '@/components/layout/portal/menus';
import PortalLayout from '@/layouts/portal-layout';

export default function TeacherLayout({ children }: { children: ReactNode }) {
    return (
        <PortalLayout menu={teacherMenu} roleLabel="Portal Guru">
            {children}
        </PortalLayout>
    );
}
