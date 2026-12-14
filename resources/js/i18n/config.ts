import i18n from 'i18next';
import ICU from 'i18next-icu';
import { initReactI18next } from 'react-i18next';

import id from '../messages/id.json';
import { isLocale, isRtl, routing } from './routing';

const syncDocument = (lng: string) => {
    if (typeof document === 'undefined') {
        return;
    }

    const locale = isLocale(lng) ? lng : routing.defaultLocale;
    document.documentElement.lang = locale;
    document.documentElement.dir = isRtl(locale) ? 'rtl' : 'ltr';
};

i18n.on('languageChanged', syncDocument);

i18n.use(ICU)
    .use(initReactI18next)
    .init({
        lng: routing.defaultLocale,
        supportedLngs: [...routing.locales],
        fallbackLng: routing.defaultLocale,
        resources: {
            id: { translation: id },
        },
        ns: ['translation'],
        defaultNS: 'translation',
        keySeparator: '.',
        nsSeparator: false, // keys/values may contain ":"
        returnNull: false,
        returnObjects: false,
        interpolation: { escapeValue: false }, // React already escapes
        react: { useSuspense: false },
    });

export default i18n;
