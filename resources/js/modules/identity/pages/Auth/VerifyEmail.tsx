import { Head, router, useForm } from '@inertiajs/react';

import AuthLayout from '../../components/AuthLayout';

export default function VerifyEmail() {
    const { post, processing } = useForm({});

    return (
        <>
            <Head title="Verifikasi Email" />

            <AuthLayout
                title="Verifikasi email"
                description="Kami sudah mengirim tautan verifikasi ke email Anda. Buka tautan tersebut sebelum melanjutkan."
            >
                <div className="space-y-3">
                    <button
                        type="button"
                        disabled={processing}
                        onClick={() => post('/email/verification-notification')}
                        className="w-full rounded-md bg-[#1F1D1A] px-3 py-2 text-sm font-medium text-white hover:bg-[#1F1D1A]/90 disabled:opacity-60"
                    >
                        Kirim ulang tautan
                    </button>

                    <button
                        type="button"
                        onClick={() => router.post('/logout')}
                        className="w-full rounded-md border border-[#1F1D1A]/15 px-3 py-2 text-sm font-medium text-[#4A463F] hover:bg-[#F1EFE9]"
                    >
                        Keluar
                    </button>
                </div>
            </AuthLayout>
        </>
    );
}
