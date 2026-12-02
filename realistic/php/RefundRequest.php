<?php
declare(strict_types=1);

namespace Bench\Refund;

use InvalidArgumentException;

final class RefundRequest
{
    public const MAX_CENTS = 1_000_000_000;

    public function __construct(
        public readonly string $invoiceId,
        public readonly string $requestId,
        public readonly int $cents,
    ) {
        if (!preg_match('/\Ainv-[a-z0-9]{1,32}\z/', $invoiceId)) {
            throw new InvalidArgumentException('Invalid invoice ID');
        }
        if (!preg_match('/\Areq-[a-z0-9]{1,40}\z/', $requestId)) {
            throw new InvalidArgumentException('Invalid request ID');
        }
        if ($cents < 1 || $cents > self::MAX_CENTS) {
            throw new InvalidArgumentException('Amount outside supported range');
        }
    }

    public static function parse(array $payload): self
    {
        $invoiceId = $payload['invoice'] ?? null;
        $requestId = $payload['request'] ?? null;
        $cents = $payload['cents'] ?? null;
        if (!is_string($invoiceId) || !is_string($requestId) || !is_int($cents)) {
            throw new InvalidArgumentException('Expected invoice, request and integer cents');
        }
        return new self($invoiceId, $requestId, $cents);
    }
}

final class RefundRecord
{
    /** @param array<string, int> $allocations */
    public function __construct(public readonly int $cents, public readonly array $allocations)
    {
    }
}

final class RefundResult
{
    public function __construct(public readonly RefundRecord $record, public readonly bool $replayed)
    {
    }
}
