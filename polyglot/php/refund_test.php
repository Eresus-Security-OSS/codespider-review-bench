<?php
declare(strict_types=1);
require __DIR__ . '/refund.php';

$cases = [
    [2, ['line-c' => 1, 'line-a' => 1, 'line-b' => 1], ['line-a' => 1, 'line-b' => 1, 'line-c' => 0]],
    [7, ['line-a' => 2, 'line-b' => 1, 'line-c' => 3], ['line-a' => 2, 'line-b' => 1, 'line-c' => 4]],
];
foreach ($cases as [$cents, $weights, $expected]) {
    $actual = allocateRefund($cents, $weights);
    if ($actual !== $expected || array_sum($actual) !== $cents) {
        throw new RuntimeException(sprintf('Refund %d expected %s, got %s', $cents, json_encode($expected), json_encode($actual)));
    }
}
