import type { ComponentType, SVGProps } from 'react';

export interface PortalMenuItem {
    key: string;
    label: string;
    icon: ComponentType<SVGProps<SVGSVGElement>>;
    path?: string;
    aliases?: string[];
    disabled?: boolean;
}

export function menuLabel(pathname: string, menu: PortalMenuItem[]): string {
    const active = menu.find((item) => item.path === pathname || item.aliases?.includes(pathname));

    return active?.label ?? 'Dashboard';
}
