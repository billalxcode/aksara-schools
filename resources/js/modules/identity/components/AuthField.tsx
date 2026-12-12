import type { InputHTMLAttributes } from 'react';

interface Props extends InputHTMLAttributes<HTMLInputElement> {
    label: string;
    error?: string;
}

export default function AuthField({ label, error, id, ...props }: Props) {
    return (
        <div>
            <label htmlFor={id} className="block text-sm font-medium">
                {label}
            </label>
            <input
                id={id}
                {...props}
                className="mt-1.5 w-full rounded-md border border-[#1F1D1A]/15 bg-[#FCFBF8] px-3 py-2 text-sm outline-none focus:border-[#1F1D1A]/45"
            />
            {error && <p className="mt-1.5 text-sm text-[#A33A2B]">{error}</p>}
        </div>
    );
}
