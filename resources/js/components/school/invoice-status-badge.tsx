import { Badge, type BadgeProps } from '@/components/ui/badge';

type BadgeColor = NonNullable<BadgeProps['color']>;

const labels: Record<string, string> = {
    draft: 'Draft',
    issued: 'Terbit',
    paid: 'Lunas',
    cancelled: 'Batal',
    partially_paid: 'Sebagian',
};

const colors: Record<string, BadgeColor> = {
    draft: 'gray',
    issued: 'info',
    paid: 'success',
    cancelled: 'gray',
    partially_paid: 'warning',
};

export function InvoiceStatusBadge({ status }: { status: string }) {
    return (
        <Badge color={colors[status] ?? 'gray'} variant="light" size="sm">
            {labels[status] ?? status}
        </Badge>
    );
}
