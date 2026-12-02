<?php
declare(strict_types=1);

namespace Bench\Refund;

use LogicException;

final class AllocateCredit
{
    public function apply(Invoice $invoice, int $cents): RefundRecord
    {
        $total = $invoice->availableCents();
        if ($cents <= 0 || $cents > $total) {
            throw new LogicException('Cannot allocate outside the invoice balance');
        }
        $shares = $fractions = [];
        $undistributed = $cents;
        foreach ($invoice->remaining as $line => $balance) {
            if ($balance === 0) {
                continue;
            }
            $numerator = $cents * $balance;
            $shares[$line] = intdiv($numerator, $total);
            $fractions[$line] = $numerator % $total;
            $undistributed -= $shares[$line];
        }
        $lines = array_keys($shares);
        usort($lines, static fn (string $a, string $b): int =>
            ($fractions[$b] <=> $fractions[$a]) ?: strcmp($a, $b));
        for ($i = 0; $i < $undistributed; ++$i) {
            ++$shares[$lines[$i]];
        }
        ksort($shares, SORT_STRING);
        return new RefundRecord($cents, $shares);
    }
}
