export const rupiah = (value: string | number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(
        Number(value || 0),
    );

const methodLabels: Record<string, string> = {
    cash: 'Tunai',
    bank_transfer: 'Transfer Bank',
    qris: 'QRIS',
    ewallet: 'E-Wallet',
    card: 'Kartu',
};

export const methodLabel = (value: string) => methodLabels[value] ?? value;
