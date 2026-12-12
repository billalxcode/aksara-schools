import { Head, usePage } from '@inertiajs/react';

interface School {
    id: number;
    name: string;
    short_name: string;
    slug: string;
    type: 'sd' | 'smp' | 'sma' | 'smk';
    timezone: string;
    locale: string;
}

interface Membership {
    id: number;
    school_id: number;
    user_id: number;
    role_id: number | null;
    status: string;
    joined_at: string | null;
}

interface Role {
    id: number;
    key: string;
    name: string;
    type: 'built_in' | 'custom';
}

interface Access {
    role: Role | null;
    permissions: string[];
}

interface Props {
    school: School;
    membership: Membership;
    access?: Access;
    [key: string]: unknown;
}

const schoolTypeLabels: Record<School['type'], string> = {
    sd: 'Sekolah Dasar',
    smp: 'Sekolah Menengah Pertama',
    sma: 'Sekolah Menengah Atas',
    smk: 'Sekolah Menengah Kejuruan',
};

function formatJoinedAt(joinedAt: string | null, timezone: string) {
    if (!joinedAt) {
        return 'Belum tercatat';
    }

    return new Intl.DateTimeFormat('id-ID', {
        day: 'numeric',
        month: 'long',
        year: 'numeric',
        timeZone: timezone,
    }).format(new Date(joinedAt));
}

export default function AccountSchool() {
    const { school, membership, access } = usePage<Props>().props;

    const rows = [
        { label: 'Jenis sekolah', value: schoolTypeLabels[school.type] },
        { label: 'Kode sekolah', value: school.slug },
        { label: 'Zona waktu', value: school.timezone },
        { label: 'Bergabung', value: formatJoinedAt(membership.joined_at, school.timezone) },
        { label: 'Peran', value: access?.role?.name ?? 'Belum ditugaskan' },
    ];

    return (
        <>
            <Head title={`Sekolah ${school.short_name}`} />

            <div className="min-h-screen bg-[#FAF8F4] text-[#1F1D1A]">
                <header className="border-b border-[#1F1D1A]/10">
                    <div className="mx-auto flex max-w-3xl items-baseline justify-between px-6 py-5">
                        <span className="text-sm font-medium tracking-[0.18em] uppercase">Aksara</span>
                        <span className="text-sm text-[#6B665E]">{school.slug}</span>
                    </div>
                </header>

                <main className="mx-auto max-w-3xl px-6 py-16 sm:py-24">
                    <p className="text-sm tracking-wide text-[#6B665E]">Akun sekolah</p>
                    <h1 className="mt-3 font-serif text-4xl leading-tight sm:text-5xl">{school.name}</h1>

                    <p className="mt-4 max-w-xl leading-relaxed text-[#4A463F]">
                        Anda masuk sebagai anggota aktif sekolah ini. Halaman ini menandai bahwa resolusi domain,
                        keanggotaan, dan data sekolah sudah terhubung.
                    </p>

                    <section className="mt-10 rounded-lg border border-[#1F1D1A]/12 bg-white">
                        <div className="flex items-center gap-2 border-b border-[#1F1D1A]/10 px-5 py-4">
                            <span className="h-2 w-2 rounded-full bg-[#2F7A4F]" aria-hidden="true" />
                            <span className="text-sm font-medium">Keanggotaan aktif</span>
                        </div>

                        <dl className="divide-y divide-[#1F1D1A]/8">
                            {rows.map((row) => (
                                <div
                                    key={row.label}
                                    className="flex flex-col gap-1 px-5 py-4 sm:flex-row sm:items-baseline sm:justify-between sm:gap-8"
                                >
                                    <dt className="text-sm text-[#6B665E]">{row.label}</dt>
                                    <dd className="text-sm font-medium sm:text-right">{row.value}</dd>
                                </div>
                            ))}
                        </dl>
                    </section>

                    <section className="mt-6 rounded-lg border border-[#1F1D1A]/12 bg-white">
                        <div className="border-b border-[#1F1D1A]/10 px-5 py-4">
                            <span className="text-sm font-medium">Izin akses</span>
                        </div>

                        {access && access.permissions.length > 0 ? (
                            <ul className="flex flex-wrap gap-2 px-5 py-4">
                                {access.permissions.map((permission) => (
                                    <li
                                        key={permission}
                                        className="rounded-md border border-[#1F1D1A]/10 bg-[#FAF8F4] px-2 py-1 font-mono text-xs text-[#4A463F]"
                                    >
                                        {permission}
                                    </li>
                                ))}
                            </ul>
                        ) : (
                            <p className="px-5 py-4 text-sm text-[#6B665E]">
                                Belum ada izin yang diberikan untuk peran ini.
                            </p>
                        )}
                    </section>

                    <p className="mt-8 text-sm text-[#6B665E]">
                        Profil sekolah, peran, dan pengaturan lain akan tersedia di portal masing-masing.
                    </p>
                </main>
            </div>
        </>
    );
}
