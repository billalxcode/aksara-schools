import type { ReactNode } from 'react';

interface Props {
    title: string;
    description?: string;
    children: ReactNode;
    footer?: ReactNode;
}

export default function AuthLayout({ title, description, children, footer }: Props) {
    return (
        <div className="flex min-h-screen flex-col items-center justify-center bg-[#FAF8F4] px-6 py-12 text-[#1F1D1A]">
            <div className="w-full max-w-sm">
                <div className="mb-8 flex items-baseline justify-between">
                    <span className="text-sm font-medium tracking-[0.18em] uppercase">Aksara</span>
                    <span className="text-sm text-[#6B665E]">Sekolah</span>
                </div>

                <div className="rounded-lg border border-[#1F1D1A]/12 bg-white p-6 sm:p-8">
                    <h1 className="font-serif text-3xl leading-tight">{title}</h1>
                    {description && <p className="mt-2 text-sm leading-relaxed text-[#6B665E]">{description}</p>}
                    <div className="mt-6">{children}</div>
                </div>

                {footer && <div className="mt-6 text-center text-sm text-[#6B665E]">{footer}</div>}
            </div>
        </div>
    );
}
