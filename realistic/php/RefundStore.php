<?php
declare(strict_types=1);

namespace Bench\Refund;

use RuntimeException;

final class WriteConflict extends RuntimeException
{
}

final class RefundStore
{
    /** @var array<string, Invoice> */
    private array $invoices = [];
    /** @var array<string, array<string, RefundRecord>> */
    private array $records = [];

    public function __construct(Invoice ...$invoices)
    {
        foreach ($invoices as $invoice) {
            $this->invoices[$invoice->id] = $invoice;
        }
    }

    public function invoice(string $id): ?Invoice
    {
        return $this->invoices[$id] ?? null;
    }

    public function refund(RefundRequest $request): ?RefundRecord
    {
        return $this->records[$request->invoiceId][$request->requestId] ?? null;
    }

    public function commit(Invoice $observed, RefundRequest $request, RefundRecord $record): void
    {
        if ($this->invoice($request->invoiceId) !== $observed || $this->refund($request) !== null) {
            throw new WriteConflict('Invoice changed before the credit could be recorded');
        }
        $updated = $observed->credit($record);
        $this->invoices[$observed->id] = $updated;
        $this->records[$observed->id][$request->requestId] = $record;
    }
}
