import { Link, usePage } from '@inertiajs/react';

import {
    Sidebar,
    SidebarContent,
    SidebarFooter,
    SidebarGroup,
    SidebarGroupContent,
    SidebarGroupLabel,
    SidebarHeader,
    SidebarMenu,
    SidebarMenuButton,
    SidebarMenuItem,
    SidebarRail,
} from '@/components/ui/sidebar';
import type { SharedProps } from '@/types/app';
import type { PortalMenuItem } from './types';

export function PortalSidebar({ menu }: { menu: PortalMenuItem[] }) {
    const { url, props } = usePage<SharedProps>();
    const pathname = url.split('?')[0];
    const schoolName = props.branding?.display_name ?? props.school?.name ?? 'Aksara';

    return (
        <Sidebar collapsible="icon">
            <SidebarHeader className="px-4 pb-4 pt-5">
                <div className="flex h-10 items-center gap-3 overflow-hidden">
                    <span className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-brand-500 text-sm font-bold text-white">
                        A
                    </span>
                    <span className="truncate text-lg font-semibold text-gray-800 group-data-[collapsible=icon]:hidden">
                        Aksara
                    </span>
                </div>
            </SidebarHeader>

            <SidebarContent>
                <SidebarGroup>
                    <SidebarGroupLabel>Menu</SidebarGroupLabel>
                    <SidebarGroupContent>
                        <SidebarMenu>
                            {menu.map((item) => {
                                const Icon = item.icon;

                                return (
                                    <SidebarMenuItem key={item.key}>
                                        <SidebarMenuButton
                                            isActive={item.path === pathname || item.aliases?.includes(pathname)}
                                            disabled={item.disabled}
                                            tooltip={item.label}
                                            render={item.disabled ? undefined : <Link href={item.path ?? '/'} />}
                                        >
                                            <Icon className="size-5" />
                                            <span>{item.label}</span>
                                            {item.disabled && (
                                                <span className="ms-auto rounded-md bg-gray-100 px-1.5 py-0.5 text-[10px] font-medium text-gray-500 group-data-[collapsible=icon]:hidden">
                                                    Segera
                                                </span>
                                            )}
                                        </SidebarMenuButton>
                                    </SidebarMenuItem>
                                );
                            })}
                        </SidebarMenu>
                    </SidebarGroupContent>
                </SidebarGroup>
            </SidebarContent>

            <SidebarFooter className="px-4 pb-5">
                <p className="truncate text-xs text-gray-500 group-data-[collapsible=icon]:hidden">{schoolName}</p>
            </SidebarFooter>

            <SidebarRail />
        </Sidebar>
    );
}
