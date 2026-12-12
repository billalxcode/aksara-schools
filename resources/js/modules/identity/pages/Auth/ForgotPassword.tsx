import { Head, Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import AuthField from '../../components/AuthField';
import AuthLayout from '../../components/AuthLayout';

interface Props {
    status?: string | null;
    [key: string]: unknown;
}

export default function ForgotPassword({ status }: Props) {
    const { data, setData, post, processing, errors } = useForm({ email: '' });

    function submit(event: FormEvent) {
        event.preventDefault();
        post('/forgot-password');
    }

    return (
        <>
            <Head title="Lupa Password" />

            <AuthLayout
                title="Lupa password"
                description="Masukkan email akun Anda. Kami akan mengirim tautan untuk membuat password baru."
            >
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

                    <button
                        type="submit"
                        disabled={processing}
                        className="w-full rounded-md bg-[#1F1D1A] px-3 py-2 text-sm font-medium text-white hover:bg-[#1F1D1A]/90 disabled:opacity-60"
                    >
                        Kirim tautan
                    </button>
                </form>
            </AuthLayout>

            <div className="mt-6 text-center text-sm">
                <Link href="/login" className="text-[#4A463F] underline underline-offset-4">
                    Kembali ke halaman masuk
                </Link>
            </div>
        </>
    );
}
