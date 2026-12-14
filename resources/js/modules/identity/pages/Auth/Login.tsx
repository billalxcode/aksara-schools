import { Head, Link, useForm, usePage } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';

import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Field, FieldError, FieldLabel } from '@/components/ui/field';
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from '@/components/ui/input-group';
import { EnvelopeIcon, EyeCloseIcon, EyeIcon } from '@/icons';
import type { SharedProps } from '@/types/app';

import AuthLayout from '../../components/AuthLayout';

interface LoginProps extends SharedProps {
    status?: string | null;
}

export default function Login() {
    const { props } = usePage<LoginProps>();
    const status = typeof props.status === 'string' ? props.status : null;

    const [showPassword, setShowPassword] = useState(false);
    const form = useForm({
        email: '',
        password: '',
        remember: false,
    });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/login', {
            onFinish: () => form.reset('password'),
        });
    };

    return (
        <>
            <Head title="Masuk" />

            <AuthLayout title="Masuk" description="Masukkan email dan password akun sekolah Anda.">
                {status && (
                    <div className="mb-5 rounded-lg bg-gray-50 px-4 py-3 text-sm text-gray-600" role="status">
                        {status}
                    </div>
                )}

                <form onSubmit={submit} className="space-y-5" noValidate>
                    <Field data-invalid={Boolean(form.errors.email)}>
                        <FieldLabel htmlFor="email" className="mb-1.5 block">
                            Email <span className="text-red-500">*</span>
                        </FieldLabel>
                        <InputGroup>
                            <InputGroupAddon align="inline-start">
                                <EnvelopeIcon className="size-5 text-gray-500" />
                            </InputGroupAddon>
                            <InputGroupInput
                                id="email"
                                type="email"
                                name="email"
                                autoComplete="email"
                                autoFocus
                                placeholder="nama@sekolah.sch.id"
                                value={form.data.email}
                                onChange={(event) => form.setData('email', event.target.value)}
                                aria-invalid={Boolean(form.errors.email)}
                            />
                        </InputGroup>
                        {form.errors.email && <FieldError>{form.errors.email}</FieldError>}
                    </Field>

                    <Field data-invalid={Boolean(form.errors.password)}>
                        <FieldLabel htmlFor="password" className="mb-1.5 block">
                            Password <span className="text-red-500">*</span>
                        </FieldLabel>
                        <InputGroup>
                            <InputGroupInput
                                id="password"
                                type={showPassword ? 'text' : 'password'}
                                name="password"
                                autoComplete="current-password"
                                placeholder="Masukkan password"
                                value={form.data.password}
                                onChange={(event) => form.setData('password', event.target.value)}
                                aria-invalid={Boolean(form.errors.password)}
                            />
                            <InputGroupAddon align="inline-end">
                                <InputGroupButton
                                    type="button"
                                    aria-label={showPassword ? 'Sembunyikan password' : 'Tampilkan password'}
                                    onClick={() => setShowPassword((value) => !value)}
                                >
                                    {showPassword ? (
                                        <EyeIcon className="size-5" />
                                    ) : (
                                        <EyeCloseIcon className="size-5" />
                                    )}
                                </InputGroupButton>
                            </InputGroupAddon>
                        </InputGroup>
                        {form.errors.password && <FieldError>{form.errors.password}</FieldError>}
                    </Field>

                    <div className="flex items-center justify-between gap-3">
                        <label className="flex items-center gap-2 text-sm text-gray-600">
                            <Checkbox
                                checked={form.data.remember}
                                onCheckedChange={(checked) => form.setData('remember', checked === true)}
                            />
                            Ingat saya
                        </label>

                        <Link
                            href="/forgot-password"
                            className="text-sm font-medium text-brand-500 hover:text-brand-600"
                        >
                            Lupa password?
                        </Link>
                    </div>

                    <Button type="submit" className="w-full" size="lg" disabled={form.processing}>
                        {form.processing ? 'Memproses...' : 'Masuk'}
                    </Button>
                </form>
            </AuthLayout>
        </>
    );
}
