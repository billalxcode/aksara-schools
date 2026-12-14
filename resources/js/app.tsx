import '../css/app.css';
import { createInertiaApp, type ResolvedComponent } from '@inertiajs/react';

import { TooltipProvider } from '@/components/ui/tooltip';
import { ThemeProvider } from '@/contexts';
import { I18nProvider } from '@/i18n';

type PageModule = { default: ResolvedComponent };

const corePages = import.meta.glob<PageModule>('./pages/**/*.tsx');
const modulePages = import.meta.glob<PageModule>('./modules/*/pages/**/*.tsx');

function loadPage(page: () => Promise<PageModule>) {
    return page().then((module) => module.default);
}

function resolvePage(name: string) {
    const core = corePages[`./pages/${name}.tsx`];

    if (core) {
        return loadPage(core);
    }

    const [namespace, ...path] = name.split('/');
    const module = modulePages[`./modules/${namespace.toLowerCase()}/pages/${path.join('/')}.tsx`];

    if (module) {
        return loadPage(module);
    }

    throw new Error(`Page not found: ${name}`);
}

void createInertiaApp({
    resolve: resolvePage,
    serverHead: true,
    progress: {
        color: '#FF383C',
    },
    withApp: (app) => (
        <ThemeProvider>
            <I18nProvider>
                <TooltipProvider>{app}</TooltipProvider>
            </I18nProvider>
        </ThemeProvider>
    ),
});
