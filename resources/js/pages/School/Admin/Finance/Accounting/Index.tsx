import { Head, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { AccountDialog, JournalDialog } from '@/components/school/accounting-dialogs';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHeader, TableRow } from '@/components/ui/table';
import { CheckCircleIcon, PlusIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { AccountRow, JournalDetail, JournalRow } from '@/types/school';
import { rupiah } from '@/utils/finance';

interface AccountingIndexProps extends SharedProps {
    accounts: AccountRow[];
    journals: JournalRow[];
    journal?: JournalDetail | null;
    accountTypes: string[];
    filters: { journalId: number; status: string };
    pagination: { page: number; perPage: number; total: number; lastPage: number };
    stats: { accounts: number; draft: number; posted: number; byType: Record<string, number> };
}

const typeLabel = (value: string) =>
    ({ asset: 'Aset', liability: 'Kewajiban', equity: 'Ekuitas', revenue: 'Pendapatan', expense: 'Beban' })[value] ??
    value;

const statusBadge = (status: string) =>
    status === 'posted' ? (
        <Badge color="success" variant="light" size="sm">
            Posted
        </Badge>
    ) : status === 'reversed' ? (
        <Badge color="gray" variant="light" size="sm">
            Reversed
        </Badge>
    ) : (
        <Badge color="warning" variant="light" size="sm">
            Draft
        </Badge>
    );

export default function AccountingIndex() {
    const { props } = usePage<AccountingIndexProps>();
    const { accounts, journals, journal, accountTypes, filters, pagination, stats } = props;
    const flashStatus = typeof props.status === 'string' ? props.status : null;
    const error = typeof props.error === 'string' ? props.error : null;

    const [accountOpen, setAccountOpen] = useState(false);
    const [journalOpen, setJournalOpen] = useState(false);

    const visit = (page: number, overrides: { status?: string; journal_id?: string } = {}) =>
        router.get(
            '/school/accounting',
            {
                status: overrides.status ?? filters.status,
                journal_id: overrides.journal_id ?? String(filters.journalId ?? ''),
                page,
            },
            { preserveState: true, replace: true },
        );

    const statCards = [
        { label: 'Akun', value: stats.accounts },
        { label: 'Jurnal draft', value: stats.draft },
        { label: 'Jurnal posted', value: stats.posted },
    ];

    const groups = accountTypes.map((type) => ({
        type,
        accounts: accounts.filter((account) => account.type === type),
    }));

    return (
        <SchoolAdminLayout>
            <Head title="Keuangan" />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
                    <div>
                        <h2 className="text-2xl font-semibold text-gray-800">Akuntansi</h2>
                        <p className="mt-1 text-sm text-gray-500">Bagan akun dan jurnal berpasangan.</p>
                    </div>
                    <div className="flex flex-wrap gap-2">
                        <Button variant="outline" onClick={() => setAccountOpen(true)}>
                            <PlusIcon className="size-4" />
                            Tambah akun
                        </Button>
                        <Button onClick={() => setJournalOpen(true)} disabled={accounts.length < 2}>
                            <PlusIcon className="size-4" />
                            Buat jurnal
                        </Button>
                    </div>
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

                <div className="grid gap-4 sm:grid-cols-3">
                    {statCards.map((card) => (
                        <Card key={card.label}>
                            <CardContent className="p-5">
                                <p className="text-sm text-gray-500">{card.label}</p>
                                <p className="mt-1 text-2xl font-semibold text-gray-800">{card.value}</p>
                            </CardContent>
                        </Card>
                    ))}
                </div>

                <div className="grid gap-4 xl:grid-cols-3">
                    <Card>
                        <CardHeader>
                            <CardTitle>Bagan akun</CardTitle>
                            <CardDescription>{accounts.length} akun per tipe</CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-4">
                            {accounts.length === 0 ? (
                                <p className="text-sm text-gray-500">Belum ada akun. Tambahkan akun terlebih dahulu.</p>
                            ) : (
                                groups
                                    .filter((group) => group.accounts.length > 0)
                                    .map((group) => (
                                        <div key={group.type}>
                                            <p className="mb-1 text-xs font-medium uppercase text-gray-400">
                                                {typeLabel(group.type)} ({group.accounts.length})
                                            </p>
                                            <ul className="space-y-1">
                                                {group.accounts.map((account) => (
                                                    <li
                                                        key={account.id}
                                                        className="flex items-center justify-between gap-2 rounded-md bg-gray-50 px-2.5 py-1.5 text-sm"
                                                    >
                                                        <span className="truncate text-gray-700">{account.name}</span>
                                                        <span className="shrink-0 font-mono text-xs text-gray-500">
                                                            {account.code}
                                                        </span>
                                                    </li>
                                                ))}
                                            </ul>
                                        </div>
                                    ))
                            )}
                        </CardContent>
                    </Card>

                    <div className="flex flex-col gap-4 xl:col-span-2">
                        <Card>
                            <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                                <div>
                                    <CardTitle>Jurnal</CardTitle>
                                    <CardDescription>{pagination.total} jurnal</CardDescription>
                                </div>
                                <select
                                    className="h-10 rounded-[10px] border border-gray-300 bg-white px-3 text-sm"
                                    value={filters.status}
                                    onChange={(event) => visit(1, { status: event.target.value })}
                                    aria-label="Filter status"
                                >
                                    <option value="">Semua status</option>
                                    <option value="draft">Draft</option>
                                    <option value="posted">Posted</option>
                                    <option value="reversed">Reversed</option>
                                </select>
                            </CardHeader>
                            <CardContent className="space-y-2">
                                {journals.length === 0 ? (
                                    <p className="text-sm text-gray-500">Belum ada jurnal.</p>
                                ) : (
                                    journals.map((entry) => (
                                        <button
                                            key={entry.id}
                                            type="button"
                                            onClick={() => visit(pagination.page, { journal_id: String(entry.id) })}
                                            className={`flex w-full items-center justify-between gap-3 rounded-lg border p-3 text-left transition-colors ${
                                                entry.id === journal?.id
                                                    ? 'border-brand-300 bg-brand-50'
                                                    : 'border-gray-100 hover:bg-gray-50'
                                            }`}
                                        >
                                            <div className="min-w-0">
                                                <p className="truncate text-sm font-medium text-gray-800">
                                                    {entry.description}
                                                </p>
                                                <p className="text-xs text-gray-500">
                                                    {entry.number ?? 'Tanpa nomor'} · {entry.entryDate}
                                                </p>
                                            </div>
                                            <div className="flex shrink-0 items-center gap-2">
                                                <span className="text-sm font-medium text-gray-700">
                                                    {rupiah(entry.total)}
                                                </span>
                                                {statusBadge(entry.status)}
                                            </div>
                                        </button>
                                    ))
                                )}

                                <div className="flex items-center justify-between pt-2">
                                    <p className="text-xs text-gray-500">
                                        Halaman {pagination.page} dari {pagination.lastPage}
                                    </p>
                                    <div className="flex gap-2">
                                        <Button
                                            variant="outline"
                                            size="sm"
                                            disabled={pagination.page <= 1}
                                            onClick={() => visit(pagination.page - 1)}
                                        >
                                            Sebelumnya
                                        </Button>
                                        <Button
                                            variant="outline"
                                            size="sm"
                                            disabled={pagination.page >= pagination.lastPage}
                                            onClick={() => visit(pagination.page + 1)}
                                        >
                                            Berikutnya
                                        </Button>
                                    </div>
                                </div>
                            </CardContent>
                        </Card>

                        {journal && (
                            <Card>
                                <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                                    <div>
                                        <CardTitle className="flex items-center gap-2">
                                            {journal.number ?? `Jurnal #${journal.id}`}
                                            {statusBadge(journal.status)}
                                        </CardTitle>
                                        <CardDescription>
                                            {journal.description} · {journal.entryDate}
                                        </CardDescription>
                                    </div>
                                    {journal.status === 'draft' && (
                                        <Button
                                            size="sm"
                                            onClick={() =>
                                                router.post(
                                                    `/school/accounting/journals/${journal.id}/post`,
                                                    {},
                                                    { preserveScroll: true },
                                                )
                                            }
                                        >
                                            Posting
                                        </Button>
                                    )}
                                </CardHeader>
                                <CardContent>
                                    <div className="overflow-x-auto">
                                        <Table>
                                            <TableHeader>
                                                <TableRow className="border-b border-gray-100">
                                                    {['Akun', 'Deskripsi', 'Debit', 'Kredit'].map((label) => (
                                                        <TableCell
                                                            key={label}
                                                            isHeader
                                                            className="py-3 text-left text-xs font-medium uppercase text-gray-500"
                                                        >
                                                            {label}
                                                        </TableCell>
                                                    ))}
                                                </TableRow>
                                            </TableHeader>
                                            <TableBody>
                                                {journal.lines.map((line) => (
                                                    <TableRow
                                                        key={line.id}
                                                        className="border-b border-gray-50 last:border-0"
                                                    >
                                                        <TableCell className="py-2 text-sm text-gray-700">
                                                            {line.account}
                                                        </TableCell>
                                                        <TableCell className="py-2 text-sm text-gray-500">
                                                            {line.description ?? '-'}
                                                        </TableCell>
                                                        <TableCell className="py-2 text-sm text-gray-700">
                                                            {line.debit !== '0' ? rupiah(line.debit) : '-'}
                                                        </TableCell>
                                                        <TableCell className="py-2 text-sm text-gray-700">
                                                            {line.credit !== '0' ? rupiah(line.credit) : '-'}
                                                        </TableCell>
                                                    </TableRow>
                                                ))}
                                                <TableRow className="bg-gray-50">
                                                    <TableCell
                                                        className="py-2 text-sm font-semibold text-gray-800"
                                                        colSpan={2}
                                                    >
                                                        Total
                                                    </TableCell>
                                                    <TableCell className="py-2 text-sm font-semibold text-gray-800">
                                                        {rupiah(journal.totals.debit)}
                                                    </TableCell>
                                                    <TableCell className="py-2 text-sm font-semibold text-gray-800">
                                                        {rupiah(journal.totals.credit)}
                                                    </TableCell>
                                                </TableRow>
                                            </TableBody>
                                        </Table>
                                    </div>
                                    <p className="mt-2 text-xs text-gray-500">
                                        {journal.totals.debit === journal.totals.credit
                                            ? 'Jurnal seimbang.'
                                            : 'Jurnal tidak seimbang.'}
                                    </p>
                                </CardContent>
                            </Card>
                        )}
                    </div>
                </div>
            </div>

            <AccountDialog open={accountOpen} onOpenChange={setAccountOpen} types={accountTypes} />
            <JournalDialog open={journalOpen} onOpenChange={setJournalOpen} accounts={accounts} />
        </SchoolAdminLayout>
    );
}
