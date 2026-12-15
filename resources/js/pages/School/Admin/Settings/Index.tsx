import { Head, router, useForm, usePage } from '@inertiajs/react';

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { CheckCircleIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { Branding, SharedProps } from '@/types/app';
import type { DomainRow, ModuleRow, SchoolSettings } from '@/types/school';

interface SettingsIndexProps extends SharedProps {
    tab: string;
    profile: SchoolSettings;
    branding: Branding;
    domains: DomainRow[];
    modules: ModuleRow[];
}

const tabs = [
    { key: 'profile', label: 'Profil Sekolah' },
    { key: 'branding', label: 'Branding' },
    { key: 'modules', label: 'Modul' },
];

const typeLabel = (value: string) => ({ sd: 'SD', smp: 'SMP', sma: 'SMA', smk: 'SMK' })[value] ?? value;

export default function SettingsIndex() {
    const { props } = usePage<SettingsIndexProps>();
    const { tab, profile, branding, domains, modules } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;
    const error = typeof props.error === 'string' ? props.error : null;

    const profileForm = useForm({
        name: profile.name,
        short_name: profile.shortName,
        legal_name: profile.legalName,
        npsn: profile.npsn,
        accreditation: profile.accreditation,
        phone: profile.phone,
        email: profile.email,
    });

    const brandingForm = useForm({
        display_name: branding.display_name,
        tagline: branding.tagline ?? '',
        motto: branding.motto ?? '',
        theme: branding.theme,
    });

    return (
        <SchoolAdminLayout>
            <Head title="Pengaturan Sekolah" />

            <div className="flex flex-col gap-6">
                <div>
                    <h2 className="text-2xl font-semibold text-gray-800">Pengaturan Sekolah</h2>
                    <p className="mt-1 text-sm text-gray-500">Profil, branding, domain, dan modul yang aktif.</p>
                </div>

                {flashStatus && (
                    <Alert variant="success">
                        <CheckCircleIcon />
                        <AlertTitle>Berhasil</AlertTitle>
                        <AlertDescription>{flashStatus}</AlertDescription>
                    </Alert>
                )}
                {error && (
                    <Alert variant="destructive">
                        <AlertTitle>Tidak dapat diproses</AlertTitle>
                        <AlertDescription>{error}</AlertDescription>
                    </Alert>
                )}

                <div className="flex w-fit gap-1 rounded-lg bg-gray-100 p-1">
                    {tabs.map((item) => (
                        <button
                            key={item.key}
                            type="button"
                            onClick={() =>
                                router.get(
                                    '/school/settings',
                                    { tab: item.key },
                                    { preserveState: true, replace: true },
                                )
                            }
                            className={`rounded-md px-3 py-1.5 text-sm font-medium ${tab === item.key ? 'bg-white text-gray-800 shadow-theme-xs' : 'text-gray-500 hover:text-gray-700'}`}
                        >
                            {item.label}
                        </button>
                    ))}
                </div>

                {tab === 'profile' && (
                    <div className="grid gap-4 xl:grid-cols-3">
                        <Card className="xl:col-span-2">
                            <CardHeader>
                                <CardTitle>Profil sekolah</CardTitle>
                                <CardDescription>Identitas resmi yang tampil pada dokumen dan portal.</CardDescription>
                            </CardHeader>
                            <CardContent>
                                <form
                                    className="grid gap-4 sm:grid-cols-2"
                                    onSubmit={(event) => {
                                        event.preventDefault();
                                        profileForm.put('/school/settings/profile', { preserveScroll: true });
                                    }}
                                >
                                    <div className="space-y-1.5 sm:col-span-2">
                                        <Label htmlFor="settings-name">Nama sekolah</Label>
                                        <Input
                                            id="settings-name"
                                            value={profileForm.data.name}
                                            onChange={(event) => profileForm.setData('name', event.target.value)}
                                        />
                                        {profileForm.errors.name && (
                                            <p className="text-sm text-red-500">{profileForm.errors.name}</p>
                                        )}
                                    </div>
                                    <div className="space-y-1.5">
                                        <Label htmlFor="settings-short">Nama pendek</Label>
                                        <Input
                                            id="settings-short"
                                            value={profileForm.data.short_name}
                                            onChange={(event) => profileForm.setData('short_name', event.target.value)}
                                        />
                                        {profileForm.errors.short_name && (
                                            <p className="text-sm text-red-500">{profileForm.errors.short_name}</p>
                                        )}
                                    </div>
                                    <div className="space-y-1.5">
                                        <Label htmlFor="settings-legal">Nama legal</Label>
                                        <Input
                                            id="settings-legal"
                                            value={profileForm.data.legal_name}
                                            onChange={(event) => profileForm.setData('legal_name', event.target.value)}
                                        />
                                        {profileForm.errors.legal_name && (
                                            <p className="text-sm text-red-500">{profileForm.errors.legal_name}</p>
                                        )}
                                    </div>
                                    <div className="space-y-1.5">
                                        <Label htmlFor="settings-npsn">NPSN</Label>
                                        <Input
                                            id="settings-npsn"
                                            value={profileForm.data.npsn}
                                            onChange={(event) => profileForm.setData('npsn', event.target.value)}
                                        />
                                        {profileForm.errors.npsn && (
                                            <p className="text-sm text-red-500">{profileForm.errors.npsn}</p>
                                        )}
                                    </div>
                                    <div className="space-y-1.5">
                                        <Label htmlFor="settings-accreditation">Akreditasi</Label>
                                        <Input
                                            id="settings-accreditation"
                                            value={profileForm.data.accreditation}
                                            onChange={(event) =>
                                                profileForm.setData('accreditation', event.target.value)
                                            }
                                        />
                                        {profileForm.errors.accreditation && (
                                            <p className="text-sm text-red-500">{profileForm.errors.accreditation}</p>
                                        )}
                                    </div>
                                    <div className="space-y-1.5">
                                        <Label htmlFor="settings-phone">Telepon</Label>
                                        <Input
                                            id="settings-phone"
                                            value={profileForm.data.phone}
                                            onChange={(event) => profileForm.setData('phone', event.target.value)}
                                        />
                                        {profileForm.errors.phone && (
                                            <p className="text-sm text-red-500">{profileForm.errors.phone}</p>
                                        )}
                                    </div>
                                    <div className="space-y-1.5">
                                        <Label htmlFor="settings-email">Email</Label>
                                        <Input
                                            id="settings-email"
                                            type="email"
                                            value={profileForm.data.email}
                                            onChange={(event) => profileForm.setData('email', event.target.value)}
                                        />
                                        {profileForm.errors.email && (
                                            <p className="text-sm text-red-500">{profileForm.errors.email}</p>
                                        )}
                                    </div>
                                    <div className="sm:col-span-2">
                                        <Button type="submit" disabled={profileForm.processing}>
                                            Simpan profil
                                        </Button>
                                    </div>
                                </form>
                            </CardContent>
                        </Card>

                        <div className="flex flex-col gap-4">
                            <Card>
                                <CardHeader>
                                    <CardTitle>Identitas tenant</CardTitle>
                                </CardHeader>
                                <CardContent className="space-y-2 text-sm">
                                    <div className="flex items-center justify-between gap-2">
                                        <span className="text-gray-500">Slug</span>
                                        <span className="font-mono text-gray-800">{profile.slug}</span>
                                    </div>
                                    <div className="flex items-center justify-between gap-2">
                                        <span className="text-gray-500">Jenjang</span>
                                        <Badge color="primary" variant="light" size="sm">
                                            {typeLabel(profile.type)}
                                        </Badge>
                                    </div>
                                    <div className="flex items-center justify-between gap-2">
                                        <span className="text-gray-500">Zona waktu</span>
                                        <span className="text-gray-800">{profile.timezone}</span>
                                    </div>
                                    <div className="flex items-center justify-between gap-2">
                                        <span className="text-gray-500">Locale</span>
                                        <span className="text-gray-800">{profile.locale}</span>
                                    </div>
                                    <div className="flex items-center justify-between gap-2">
                                        <span className="text-gray-500">Status</span>
                                        <Badge color="success" variant="light" size="sm">
                                            {profile.status}
                                        </Badge>
                                    </div>
                                </CardContent>
                            </Card>

                            <Card>
                                <CardHeader>
                                    <CardTitle>Domain</CardTitle>
                                    <CardDescription>Subdomain dan domain custom sekolah.</CardDescription>
                                </CardHeader>
                                <CardContent className="space-y-2">
                                    {domains.length === 0 ? (
                                        <p className="text-sm text-gray-500">Belum ada domain.</p>
                                    ) : (
                                        domains.map((domain) => (
                                            <div key={domain.id} className="rounded-lg border border-gray-100 p-3">
                                                <div className="flex items-center justify-between gap-2">
                                                    <p className="truncate text-sm font-medium text-gray-800">
                                                        {domain.domain}
                                                    </p>
                                                    <div className="flex shrink-0 gap-1">
                                                        {domain.is_primary && (
                                                            <Badge color="success" variant="light" size="sm">
                                                                Utama
                                                            </Badge>
                                                        )}
                                                        <Badge color="gray" variant="light" size="sm">
                                                            {domain.type}
                                                        </Badge>
                                                    </div>
                                                </div>
                                                <p className="mt-1 text-xs text-gray-500">
                                                    {domain.verified_at ? 'Terverifikasi' : 'Belum terverifikasi'} ·{' '}
                                                    {domain.dns_status ?? 'tanpa status DNS'}
                                                </p>
                                            </div>
                                        ))
                                    )}
                                </CardContent>
                            </Card>
                        </div>
                    </div>
                )}

                {tab === 'branding' && (
                    <div className="grid gap-4 xl:grid-cols-2">
                        <Card>
                            <CardHeader>
                                <CardTitle>Branding sekolah</CardTitle>
                                <CardDescription>Nama tampilan, tagline, motto, dan preset tema.</CardDescription>
                            </CardHeader>
                            <CardContent>
                                <form
                                    className="space-y-4"
                                    onSubmit={(event) => {
                                        event.preventDefault();
                                        brandingForm.put('/school/settings/branding', { preserveScroll: true });
                                    }}
                                >
                                    <div className="space-y-1.5">
                                        <Label htmlFor="branding-display">Nama tampilan</Label>
                                        <Input
                                            id="branding-display"
                                            value={brandingForm.data.display_name}
                                            onChange={(event) =>
                                                brandingForm.setData('display_name', event.target.value)
                                            }
                                        />
                                        {brandingForm.errors.display_name && (
                                            <p className="text-sm text-red-500">{brandingForm.errors.display_name}</p>
                                        )}
                                    </div>
                                    <div className="space-y-1.5">
                                        <Label htmlFor="branding-tagline">Tagline</Label>
                                        <Input
                                            id="branding-tagline"
                                            value={brandingForm.data.tagline}
                                            onChange={(event) => brandingForm.setData('tagline', event.target.value)}
                                        />
                                        {brandingForm.errors.tagline && (
                                            <p className="text-sm text-red-500">{brandingForm.errors.tagline}</p>
                                        )}
                                    </div>
                                    <div className="space-y-1.5">
                                        <Label htmlFor="branding-motto">Motto</Label>
                                        <Input
                                            id="branding-motto"
                                            value={brandingForm.data.motto}
                                            onChange={(event) => brandingForm.setData('motto', event.target.value)}
                                        />
                                        {brandingForm.errors.motto && (
                                            <p className="text-sm text-red-500">{brandingForm.errors.motto}</p>
                                        )}
                                    </div>
                                    <div className="space-y-1.5">
                                        <Label htmlFor="branding-theme">Preset tema</Label>
                                        <Input
                                            id="branding-theme"
                                            value={brandingForm.data.theme}
                                            onChange={(event) => brandingForm.setData('theme', event.target.value)}
                                            placeholder="default"
                                        />
                                        {brandingForm.errors.theme && (
                                            <p className="text-sm text-red-500">{brandingForm.errors.theme}</p>
                                        )}
                                    </div>
                                    <Button type="submit" disabled={brandingForm.processing}>
                                        Simpan branding
                                    </Button>
                                </form>
                            </CardContent>
                        </Card>

                        <Card>
                            <CardHeader>
                                <CardTitle>Preview</CardTitle>
                                <CardDescription>Tampilan ringkas branding pada shell.</CardDescription>
                            </CardHeader>
                            <CardContent>
                                <div className="rounded-xl border border-gray-100 bg-gray-50 p-6">
                                    <div className="flex items-center gap-3">
                                        <span className="flex size-10 items-center justify-center rounded-lg bg-brand-500 text-base font-bold text-white">
                                            A
                                        </span>
                                        <div>
                                            <p className="text-lg font-semibold text-gray-800">
                                                {brandingForm.data.display_name || branding.display_name}
                                            </p>
                                            <p className="text-sm text-gray-500">
                                                {brandingForm.data.tagline || 'Tagline sekolah'}
                                            </p>
                                        </div>
                                    </div>
                                    <p className="mt-4 text-sm italic text-gray-500">
                                        {brandingForm.data.motto || 'Motto sekolah'}
                                    </p>
                                    <p className="mt-4 text-xs text-gray-400">
                                        Tema: {brandingForm.data.theme || 'default'}
                                    </p>
                                </div>
                            </CardContent>
                        </Card>
                    </div>
                )}

                {tab === 'modules' && (
                    <Card>
                        <CardHeader>
                            <CardTitle>Modul sekolah</CardTitle>
                            <CardDescription>
                                Modul inti selalu aktif; modul lain dapat diaktifkan per sekolah.
                            </CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-2">
                            {modules.map((module) => (
                                <div
                                    key={module.key}
                                    className="flex flex-col gap-2 rounded-lg border border-gray-100 p-4 sm:flex-row sm:items-center sm:justify-between"
                                >
                                    <div className="min-w-0">
                                        <div className="flex flex-wrap items-center gap-2">
                                            <p className="text-sm font-medium text-gray-800">{module.name}</p>
                                            <Badge color="gray" variant="light" size="sm">
                                                {module.tier}
                                            </Badge>
                                            {module.required && (
                                                <Badge color="primary" variant="light" size="sm">
                                                    Inti
                                                </Badge>
                                            )}
                                            <Badge
                                                color={module.enabled ? 'success' : 'gray'}
                                                variant="light"
                                                size="sm"
                                            >
                                                {module.enabled ? 'Aktif' : 'Nonaktif'}
                                            </Badge>
                                        </div>
                                        <p className="mt-1 text-xs text-gray-500">{module.description}</p>
                                    </div>
                                    <Button
                                        size="sm"
                                        variant={module.enabled ? 'outline' : 'default'}
                                        disabled={module.required}
                                        onClick={() =>
                                            router.post(
                                                `/school/settings/modules/${module.key}/toggle`,
                                                {},
                                                { preserveScroll: true },
                                            )
                                        }
                                    >
                                        {module.enabled ? 'Nonaktifkan' : 'Aktifkan'}
                                    </Button>
                                </div>
                            ))}
                        </CardContent>
                    </Card>
                )}
            </div>
        </SchoolAdminLayout>
    );
}
