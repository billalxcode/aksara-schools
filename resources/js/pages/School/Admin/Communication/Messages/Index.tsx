import { Head, router, useForm, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import { ConversationFormDialog } from '@/components/school/conversation-form-dialog';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { PlusIcon, SendIcon } from '@/icons';
import SchoolAdminLayout from '@/layouts/school-admin-layout';
import type { SharedProps } from '@/types/app';
import type { ConversationDetail, ConversationRow, MemberOption, MessageRow } from '@/types/school';

interface MessagesIndexProps extends SharedProps {
    conversations: ConversationRow[];
    conversation?: ConversationDetail | null;
    thread: MessageRow[];
    members: MemberOption[];
    filters: { conversationId: number };
}

const timeLabel = (value?: string) =>
    value ? new Intl.DateTimeFormat('id-ID', { dateStyle: 'short', timeStyle: 'short' }).format(new Date(value)) : '';

const conversationTitle = (conversation: { title?: string; type: string }) =>
    conversation.title ?? (conversation.type === 'group' ? 'Grup' : 'Percakapan langsung');

export default function MessagesIndex() {
    const { props } = usePage<MessagesIndexProps>();
    const { conversations, conversation, thread, members, filters } = props;

    const [dialogOpen, setDialogOpen] = useState(false);
    const bottomRef = useRef<HTMLDivElement>(null);
    const form = useForm({ body: '' });

    useEffect(() => {
        bottomRef.current?.scrollIntoView({ block: 'end' });
    }, [conversation?.id, thread.length]);

    const visit = (conversationID: number) =>
        router.get('/school/messages', { conversation_id: conversationID }, { preserveState: true, replace: true });

    const send = () => {
        if (!conversation || form.data.body.trim() === '') {
            return;
        }

        form.post(`/school/messages/${conversation.id}/send`, {
            preserveScroll: true,
            onSuccess: () => form.reset('body'),
        });
    };

    return (
        <SchoolAdminLayout>
            <Head title="Komunikasi" />

            <div className="flex flex-col gap-6">
                <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
                    <div>
                        <h2 className="text-2xl font-semibold text-gray-800">Pesan</h2>
                        <p className="mt-1 text-sm text-gray-500">Percakapan internal antar anggota sekolah.</p>
                    </div>
                    <Button onClick={() => setDialogOpen(true)} disabled={members.length === 0}>
                        <PlusIcon className="size-4" />
                        Percakapan baru
                    </Button>
                </div>

                <div className="grid gap-4 xl:grid-cols-[320px_1fr]">
                    <Card className="h-fit">
                        <CardHeader>
                            <CardTitle>Percakapan</CardTitle>
                            <CardDescription>{conversations.length} percakapan</CardDescription>
                        </CardHeader>
                        <CardContent className="max-h-[560px] space-y-2 overflow-y-auto">
                            {conversations.length === 0 ? (
                                <p className="text-sm text-gray-500">Belum ada percakapan.</p>
                            ) : (
                                conversations.map((item) => (
                                    <button
                                        key={item.id}
                                        type="button"
                                        onClick={() => visit(item.id)}
                                        className={`w-full rounded-lg border p-3 text-left transition-colors ${
                                            item.id === conversation?.id
                                                ? 'border-brand-300 bg-brand-50'
                                                : 'border-gray-100 hover:bg-gray-50'
                                        }`}
                                    >
                                        <div className="flex items-center justify-between gap-2">
                                            <p className="truncate text-sm font-medium text-gray-800">
                                                {conversationTitle(item)}
                                            </p>
                                            <span className="shrink-0 text-[10px] text-gray-400">
                                                {timeLabel(item.lastMessageAt)}
                                            </span>
                                        </div>
                                        <p className="mt-0.5 text-xs capitalize text-gray-500">
                                            {item.type === 'group' ? 'Grup' : 'Langsung'}
                                        </p>
                                    </button>
                                ))
                            )}
                        </CardContent>
                    </Card>

                    <Card className="flex min-h-[560px] flex-col">
                        <CardHeader className="border-b border-gray-100">
                            <CardTitle>{conversation ? conversationTitle(conversation) : 'Pilih percakapan'}</CardTitle>
                            <CardDescription>
                                {conversation
                                    ? `${conversation.memberCount} anggota: ${conversation.members.map((member) => member.name ?? 'Anggota').join(', ')}`
                                    : 'Belum ada percakapan dipilih'}
                            </CardDescription>
                        </CardHeader>
                        <CardContent className="flex flex-1 flex-col gap-4 pt-4">
                            <div className="flex-1 space-y-3 overflow-y-auto pe-1" style={{ maxHeight: '420px' }}>
                                {!conversation ? (
                                    <p className="py-16 text-center text-sm text-gray-500">
                                        Pilih percakapan dari daftar.
                                    </p>
                                ) : thread.length === 0 ? (
                                    <p className="py-16 text-center text-sm text-gray-500">
                                        Belum ada pesan. Mulai percakapan.
                                    </p>
                                ) : (
                                    thread.map((message) => (
                                        <div
                                            key={message.id}
                                            className={`flex ${message.mine ? 'justify-end' : 'justify-start'}`}
                                        >
                                            <div
                                                className={`max-w-[80%] rounded-2xl px-4 py-2 text-sm ${message.mine ? 'bg-brand-500 text-white' : 'bg-gray-100 text-gray-800'}`}
                                            >
                                                {!message.mine && message.sender && (
                                                    <p className="mb-0.5 text-xs font-medium text-gray-500">
                                                        {message.sender}
                                                    </p>
                                                )}
                                                <p className="whitespace-pre-line">{message.body}</p>
                                                <p
                                                    className={`mt-1 text-[10px] ${message.mine ? 'text-white/70' : 'text-gray-400'}`}
                                                >
                                                    {timeLabel(message.createdAt)}
                                                </p>
                                            </div>
                                        </div>
                                    ))
                                )}
                                <div ref={bottomRef} />
                            </div>

                            <form
                                className="flex gap-2 border-t border-gray-100 pt-4"
                                onSubmit={(event) => {
                                    event.preventDefault();
                                    send();
                                }}
                            >
                                <Input
                                    placeholder={conversation ? 'Tulis pesan...' : 'Pilih percakapan dulu'}
                                    value={form.data.body}
                                    disabled={!conversation}
                                    onChange={(event) => form.setData('body', event.target.value)}
                                    aria-label="Isi pesan"
                                />
                                <Button
                                    type="submit"
                                    disabled={!conversation || form.processing || form.data.body.trim() === ''}
                                >
                                    <SendIcon className="size-4" />
                                    Kirim
                                </Button>
                            </form>
                            {form.errors.body && <p className="text-sm text-red-500">{form.errors.body}</p>}
                        </CardContent>
                    </Card>
                </div>
            </div>

            <ConversationFormDialog open={dialogOpen} onOpenChange={setDialogOpen} members={members} />
        </SchoolAdminLayout>
    );
}
