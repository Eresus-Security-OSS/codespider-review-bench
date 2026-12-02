<?php
declare(strict_types=1);

use Bench\Refund\AllocateCredit;
use Bench\Refund\Invoice;
use Bench\Refund\RefundController;
use Bench\Refund\RefundRecord;
use Bench\Refund\RefundRequest;
use Bench\Refund\RefundService;
use Bench\Refund\RefundStore;
use Bench\Refund\WriteConflict;

foreach (['RefundRequest', 'Invoice', 'AllocateCredit', 'RefundStore', 'RefundService', 'RefundController'] as $file) {
    require __DIR__ . '/' . $file . '.php';
}

function same(mixed $expected, mixed $actual, string $name): void
{
    if ($expected !== $actual) {
        throw new RuntimeException($name . ': expected ' . var_export($expected, true) . ', got ' . var_export($actual, true));
    }
}

$store = new RefundStore(
    Invoice::open('inv-sample', ['line-z' => 300, 'line-a' => 300, 'line-middle' => 400]),
    Invoice::open('inv-other', ['line-item' => 500]),
);
$controller = new RefundController(new RefundService($store, new AllocateCredit()));
$request = ['invoice' => 'inv-sample', 'request' => 'req-first', 'cents' => 700];

$created = $controller->submit($request);
same(201, $created['status'], 'initial response');
same(['line-a' => 210, 'line-middle' => 280, 'line-z' => 210], $created['body']['allocations'], 'exact line allocations');
same(300, $store->invoice('inv-sample')->availableCents(), 'remaining balance after first credit');

same(201, $controller->submit(['invoice' => 'inv-sample', 'request' => 'req-final', 'cents' => 300])['status'], 'remaining credit');
$replay = $controller->submit($request);
same(200, $replay['status'], 'original receipt must replay after the invoice balance is exhausted');
same($created['body'], $replay['body'], 'receipt on replay is identical');
same(0, $store->invoice('inv-sample')->availableCents(), 'replay cannot debit again');

$changed = $request;
$changed['cents'] = 10;
same(409, $controller->submit($changed)['status'], 'different amount under same key');
$other = $changed;
$other['invoice'] = 'inv-other';
same(201, $controller->submit($other)['status'], 'same key on a different invoice');
same(490, $store->invoice('inv-other')->availableCents(), 'other invoice credit');
same(400, $controller->submit(['invoice' => 'inv-other', 'request' => 'req-float', 'cents' => 1.5])['status'], 'strict integer cents');
same(404, $controller->submit(['invoice' => 'inv-missing', 'request' => 'req-unknown', 'cents' => 50])['status'], 'unknown invoice');
same(422, $controller->submit(['invoice' => 'inv-other', 'request' => 'req-toolarge', 'cents' => 491])['status'], 'insufficient balance');
same(490, $store->invoice('inv-other')->availableCents(), 'rejected request cannot change balance');

$observed = $store->invoice('inv-other');
$saved = new RefundRequest('inv-other', 'req-new', 15);
$store->commit($observed, $saved, new RefundRecord(15, ['line-item' => 15]));
$stale = new RefundRequest('inv-other', 'req-stale', 15);
try {
    $store->commit($observed, $stale, new RefundRecord(15, ['line-item' => 15]));
    throw new RuntimeException('Expected stale snapshot to reject the second credit');
} catch (WriteConflict) {
    same(null, $store->refund($stale), 'failed commit leaves no replay record');
    same(475, $store->invoice('inv-other')->availableCents(), 'stale snapshot did not overwrite the current balance');
}
