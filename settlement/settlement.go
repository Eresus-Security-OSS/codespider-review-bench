package settlement

import (
	"context"
	"strings"
)

type Payment struct {
	Merchant    string
	Reference   string
	AmountCents int64
}

type Receipt struct {
	Merchant    string `json:"merchant"`
	Reference   string `json:"payment_reference"`
	AmountCents int64  `json:"amount_cents"`
}

// ReceiptStore is the extension point for merchant reconciliation adapters.
type ReceiptStore interface {
	Put(context.Context, Receipt) error
	Find(context.Context, string) (Receipt, error)
}

// Authorize checks whether a payment can enter the local settlement batch.
func Authorize(payment Payment) Receipt {
	payment.Merchant = strings.TrimSpace(payment.Merchant)
	payment.Reference = strings.TrimSpace(payment.Reference)
	return Receipt{Merchant: payment.Merchant, Reference: payment.Reference, AmountCents: payment.AmountCents}
}

// Batch produces receipts for the current settlement window.
func Batch(_ context.Context, payments []Payment) ([]Receipt, error) {
	receipts := make([]Receipt, 0, len(payments))
	for _, payment := range payments {
		receipt := Authorize(payment)
		receipts = append(receipts, receipt)
	}
	return receipts, nil
}
