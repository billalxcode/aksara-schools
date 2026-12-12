import { Head, Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import AuthField from '../../components/AuthField';
import AuthLayout from '../../components/AuthLayout';

interface Props {
    status?: string | null;
    [key: string]: unknown;
}

export default function Login({ status }: Props) {
    const { data, setData, post, processing, errors } = useForm({
        email: '',
        password: '',
        remember: false,
    });

    function submit(event: FormEvent) {
        event.preventDefault();
        post('/login');
    }

    return (
        <>
            <Head title="Masuk" />

            <AuthLayout title="Masuk" description="Gunakan email dan password akun sekolah Anda.">
                {status && <p className="mb-4 rounded-md bg-[#F1EFE9] px-3 py-2 text-sm text-[#4A463F]">{status}</p>}

                <form onSubmit={submit} className="space-y-5">
                    <AuthField
                        id="email"
                        label="Email"
                        type="email"
                        name="email"
                        autoComplete="email"
                        autoFocus
                        value={data.email}
                        onChange={(event) => setData('email', event.target.value)}
                        error={errors.email}
                    />

                    <AuthField
                        id="password"
                        label="Password"
                        type="password"
                        name="password"
                        autoComplete="current-password"
                        value={data.password}
                        onChange={(event) => setData('password', event.target.value)}
                        error={errors.password}
                    />

                    <label className="flex items-center gap-2 text-sm text-[#4A463F]">
                        <input
                            type="checkbox"
                            checked={data.remember}
                            onChange={(event) => setData('remember', event.target.checked)}
                            className="h-4 w-4 rounded border-[#1F1D1A]/25"
                        />
                        Ingat saya
                    </label>

                    <button
                        type="submit"
                        disabled={processing}
                        className="w-full rounded-md bg-[#1F1D1A] px-3 py-2 text-sm font-medium text-white hover:bg-[#1F1D1A]/90 disabled:opacity-60"
                    >
                        Masuk
                    </button>
                </form>
            </AuthLayout>

            <div className="mt-6 text-center text-sm">
                <Link href="/forgot-password" className="text-[#4A463F] underline underline-offset-4">
                    Lupa password?
                </Link>
            </div>
        </>
    );
}
