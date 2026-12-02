<?php
declare(strict_types=1);

namespace Bench\Refund;

use DomainException;

final class InvoiceNotFound extends DomainException {}
final class InsufficientBalance extends DomainException {}
final class ConflictingRefund extends DomainException {}

final class RefundService
{
    public function __construct(private RefundStore $store, private AllocateCredit $allocation)
    {
    }

    public function submit(RefundRequest $request): RefundResult
    {
        $invoice = $this->store->invoice($request->invoiceId);
        if ($invoice === null) {
            throw new InvoiceNotFound('Unknown invoice');
        }
        if ($request->cents > $invoice->availableCents()) {
            throw new InsufficientBalance('Refund exceeds remaining invoice balance');
        }
        $record = $this->store->refund($request);
        if ($record !== null) {
            if ($record->cents !== $request->cents) {
                throw new ConflictingRefund('Request ID already has a different amount');
            }
            return new RefundResult($record, true);
        }
        $record = $this->allocation->apply($invoice, $request->cents);
        $this->store->commit($invoice, $request, $record);
        return new RefundResult($record, false);
    }
}
