<?php
declare(strict_types=1);

namespace Bench\Refund;

use InvalidArgumentException;

final class RefundController
{
    public function __construct(private RefundService $service)
    {
    }

    /** @return array{status: int, body: array} */
    public function submit(array $payload): array
    {
        try {
            $request = RefundRequest::parse($payload);
            $result = $this->service->submit($request);
        } catch (InvalidArgumentException $error) {
            return self::error(400, $error);
        } catch (InvoiceNotFound $error) {
            return self::error(404, $error);
        } catch (ConflictingRefund | WriteConflict $error) {
            return self::error(409, $error);
        } catch (InsufficientBalance $error) {
            return self::error(422, $error);
        }
        return [
            'status' => $result->replayed ? 200 : 201,
            'body' => [
                'invoice' => $request->invoiceId,
                'request' => $request->requestId,
                'cents' => $result->record->cents,
                'allocations' => $result->record->allocations,
            ],
        ];
    }

    private static function error(int $status, \Exception $error): array
    {
        return ['status' => $status, 'body' => ['error' => $error->getMessage()]];
    }
}
