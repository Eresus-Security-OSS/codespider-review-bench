<?php
declare(strict_types=1);

/** @param array<string, int> $weights Positive weights, bounded to 10,000 each. */
function allocateRefund(int $cents, array $weights): array
{
    $totalWeight = array_sum($weights);
    $shares = [];
    $remainders = [];
    $remaining = $cents;
    foreach ($weights as $id => $weight) {
        $numerator = $cents * $weight;
        $shares[$id] = intdiv($numerator, $totalWeight);
        $remainders[$id] = $numerator % $totalWeight;
        $remaining -= $shares[$id];
    }
    $ids = array_keys($shares);
    usort($ids, static function (string $a, string $b) use ($remainders): int {
        return ($remainders[$b] <=> $remainders[$a]) ?: strcmp($a, $b);
    });
    for ($i = 0; $i < $remaining; $i++) {
        $shares[$ids[$i]]++;
    }
    ksort($shares, SORT_STRING);
    return $shares;
}
