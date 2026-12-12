import { Head, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';

import AuthField from '../../components/AuthField';
import AuthLayout from '../../components/AuthLayout';

interface Props {
    token: string;
    email: string;
    [key: string]: unknown;
}

export default function ResetPassword() {
    const { token, email } = usePage<Props>().props;

    const { data, setData, post, processing, errors } = useForm({
        token,
        email,
        password: '',
        password_confirmation: '',
    });

    function submit(event: FormEvent) {
        event.preventDefault();
        post('/reset-password');
    }

    return (
        <>
            <Head title="Password Baru" />

            <AuthLayout title="Password baru" description="Buat password baru untuk akun Anda.">
                <form onSubmit={submit} className="space-y-5">
                    <AuthField
                        id="email"
                        label="Email"
                        type="email"
                        name="email"
                        autoComplete="email"
                        value={data.email}
                        onChange={(event) => setData('email', event.target.value)}
                        error={errors.email}
                    />

                    <AuthField
                        id="password"
                        label="Password baru"
                        type="password"
                        name="password"
                        autoComplete="new-password"
                        autoFocus
                        value={data.password}
                        onChange={(event) => setData('password', event.target.value)}
                        error={errors.password}
                    />

                    <AuthField
                        id="password_confirmation"
                        label="Ulangi password"
                        type="password"
                        name="password_confirmation"
                        autoComplete="new-password"
                        value={data.password_confirmation}
                        onChange={(event) => setData('password_confirmation', event.target.value)}
                    />

                    <input type="hidden" name="token" value={data.token} />

                    <button
                        type="submit"
                        disabled={processing}
                        className="w-full rounded-md bg-[#1F1D1A] px-3 py-2 text-sm font-medium text-white hover:bg-[#1F1D1A]/90 disabled:opacity-60"
                    >
                        Simpan password
                    </button>
                </form>
            </AuthLayout>
        </>
    );
}
