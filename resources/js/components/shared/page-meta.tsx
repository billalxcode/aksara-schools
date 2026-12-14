import { Head } from '@inertiajs/react';

export function PageMeta({ title, description }: { title: string; description: string }) {
    return (
        <Head title={title}>
            <meta name="description" content={description} />
        </Head>
    );
}
