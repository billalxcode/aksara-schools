import type { ComponentType } from 'react';

// Direct imports (not the `@/icons` barrel) keep this module's graph small.
import { UsFlagIcon } from '@/icons/flags';

import { type Locale, isRtl, routing } from './routing';

export interface Language {
    id: Locale;
    /** Native display name. */
    name: string;
    /** Short code shown in compact UI (e.g. the dropdown trigger). */
    shortName: string;
    FlagIcon: ComponentType<{ className?: string }>;
    badge?: string;
}

export const languages: readonly Language[] = [{ id: 'en', name: 'English', shortName: 'EN', FlagIcon: UsFlagIcon }];

const defaultLanguage = languages.find((l) => l.id === routing.defaultLocale) as Language;

export const getLanguage = (locale: Locale): Language => languages.find((l) => l.id === locale) ?? defaultLanguage;

export { isRtl };
