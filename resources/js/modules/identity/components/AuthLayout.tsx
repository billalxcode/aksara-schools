import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import GridShape from '@/components/shared/grid-shape';
import { ChevronLeftIcon } from '@/icons';
import type { SharedProps } from '@/types/app';

interface Props {
    title: string;
    description?: string;
    children: ReactNode;
    footer?: ReactNode;
}

/**
 * Split-screen auth shell based on the TailAdmin auth layout: form on the left,
 * brand panel on the right.
 */
export default function AuthLayout({ title, description, children, footer }: Props) {
    const { props } = usePage<SharedProps>();
    const schoolName = props.branding?.display_name ?? props.school?.name ?? 'Aksara';
    const isSchool = Boolean(props.school);

    return (
        <div className="relative z-1 bg-white p-6 sm:p-0">
            <div className="relative flex min-h-screen w-full flex-col justify-center lg:flex-row">
                <div className="flex w-full flex-1 flex-col lg:w-1/2">
                    <div className="mx-auto mb-5 w-full max-w-md sm:pt-10">
                        <Link
                            href="/"
                            className="inline-flex items-center gap-1 text-sm text-gray-500 transition-colors hover:text-gray-700"
                        >
                            <ChevronLeftIcon className="size-4" />
                            Kembali ke beranda
                        </Link>
                    </div>

                    <div className="mx-auto flex w-full max-w-md flex-1 flex-col justify-center pb-10">
                        <div className="mb-6 sm:mb-8">
                            <h1 className="mb-2 text-2xl font-semibold text-gray-800 sm:text-3xl">{title}</h1>
                            {description && <p className="text-sm text-gray-500">{description}</p>}
                        </div>

                        {children}

                        {footer && <div className="mt-6 text-sm text-gray-500">{footer}</div>}
                    </div>
                </div>

                <div className="relative hidden min-h-screen w-full items-center justify-center bg-brand-950 lg:grid lg:w-1/2">
                    <div className="z-1 flex h-full items-center justify-center">
                        <GridShape />

                        <div className="flex max-w-xs flex-col items-center px-6 text-center">
                            <span className="mb-4 text-3xl font-semibold tracking-tight text-white">Aksara</span>
                            <p className="text-gray-300">
                                {isSchool ? `Portal masuk ${schoolName}` : 'Sistem manajemen sekolah'}
                            </p>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    );
}
