import { Link as InertiaLink, router, usePage } from '@inertiajs/react';
import type { ComponentProps } from 'react';

/**
 * Minimal react-router-compatible surface for the copied TailAdmin components.
 * Navigation and location come from Inertia instead of a client-side router.
 */
type LinkProps = Omit<ComponentProps<typeof InertiaLink>, 'href'> & {
    to: string;
};

export function Link({ to, ...props }: LinkProps) {
    return <InertiaLink href={to} {...props} />;
}

export function useLocation() {
    const { url } = usePage();
    const [pathname, query] = url.split('?');

    return { pathname, search: query ? `?${query}` : '', hash: '' };
}

export function useNavigate() {
    return (to: string, options?: { replace?: boolean }) => {
        router.visit(to, { replace: options?.replace });
    };
}

/**
 * Inertia passes the page as children of its layout, so there is no nested
 * outlet to render.
 */
export function Outlet() {
    return null;
}
