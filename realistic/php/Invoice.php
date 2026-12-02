<?php
declare(strict_types=1);

namespace Bench\Refund;

use InvalidArgumentException;
use LogicException;

final class Invoice
{
    /** @param array<string, int> $remaining */
    private function __construct(public readonly string $id, public readonly array $remaining)
    {
    }

    /** @param array<string, int> $purchased */
    public static function open(string $id, array $purchased): self
    {
        if ($purchased === [] || count($purchased) > 100) {
            throw new InvalidArgumentException('Expected between 1 and 100 invoice lines');
        }
        foreach ($purchased as $line => $cents) {
            if (!is_string($line) || !preg_match('/\Aline-[a-z0-9]{1,32}\z/', $line)
                || !is_int($cents) || $cents < 1 || $cents > RefundRequest::MAX_CENTS) {
                throw new InvalidArgumentException('Invalid invoice line');
            }
        }
        return new self($id, $purchased);
    }

    public function availableCents(): int
    {
        return array_sum($this->remaining);
    }

    public function credit(RefundRecord $record): self
    {
        if (array_sum($record->allocations) !== $record->cents) {
            throw new LogicException('Allocations must conserve the requested cents');
        }
        $remaining = $this->remaining;
        foreach ($record->allocations as $line => $cents) {
            if (!array_key_exists($line, $remaining) || $cents < 0 || $cents > $remaining[$line]) {
                throw new LogicException('Allocation exceeds line capacity');
            }
            $remaining[$line] -= $cents;
        }
        return new self($this->id, $remaining);
    }
}
