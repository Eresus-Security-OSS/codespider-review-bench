package settlement

import (
	"context"
	"errors"
	"strings"
)

var errInvalidPayment = errors.New("payment needs a merchant, reference, and positive amount")

type Payment struct {
	Merchant    string
	Reference   string
	AmountCents int64
}

type Receipt struct {
	Merchant    string `json:"merchant"`
	Reference   string `json:"transaction_id"`
	AmountCents int64  `json:"amount_cents"`
}

// ReceiptStore is the extension point for merchant reconciliation adapters.
type ReceiptStore interface {
	Put(context.Context, Receipt) error
}

// Authorize checks whether a payment can enter the local settlement batch.
func Authorize(ctx context.Context, payment Payment) (Receipt, error) {
	if err := ctx.Err(); err != nil {
		return Receipt{}, err
	}
	payment = normalizePayment(payment)
	if payment.Merchant == "" || payment.Reference == "" || payment.AmountCents <= 0 {
		return Receipt{}, errInvalidPayment
	}
	return Receipt{Merchant: payment.Merchant, Reference: payment.Reference, AmountCents: payment.AmountCents}, nil
}

func normalizePayment(payment Payment) Payment {
	payment.Merchant = strings.TrimSpace(payment.Merchant)
	payment.Reference = strings.TrimSpace(payment.Reference)
	return payment
}

// Batch stops processing when an authorization fails.
func Batch(ctx context.Context, payments []Payment) ([]Receipt, error) {
	receipts := make([]Receipt, 0, len(payments))
	for _, payment := range payments {
		receipt, err := Authorize(ctx, payment)
		if err != nil {
			return nil, err
		}
		receipts = append(receipts, receipt)
	}
	return receipts, nil
}
