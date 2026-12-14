import type { ImgHTMLAttributes } from 'react';

import deFlag from './flag-de.svg?url';
import esFlag from './flag-es.svg?url';
import saFlag from './flag-sa.svg?url';
import usFlag from './flag-us.svg?url';

export function DeFlagIcon(props: ImgHTMLAttributes<HTMLImageElement>) {
    return <img src={deFlag} alt="DE" {...props} />;
}

export function EsFlagIcon(props: ImgHTMLAttributes<HTMLImageElement>) {
    return <img src={esFlag} alt="ES" {...props} />;
}

export function SaFlagIcon(props: ImgHTMLAttributes<HTMLImageElement>) {
    return <img src={saFlag} alt="SA" {...props} />;
}

export function UsFlagIcon(props: ImgHTMLAttributes<HTMLImageElement>) {
    return <img src={usFlag} alt="US" {...props} />;
}
