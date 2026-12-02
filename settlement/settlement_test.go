package settlement_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/Eresus-Security-OSS/codespider-review-bench/settlement"
)

func TestBatchReceiptWireFormat(t *testing.T) {
	receipts, err := settlement.Batch(context.Background(), []settlement.Payment{
		{Merchant: " shop-42 ", Reference: " pay-17 ", AmountCents: 4999},
	})
	if err != nil {
		t.Fatal(err)
	}
	wire, err := json.Marshal(receipts)
	if err != nil {
		t.Fatal(err)
	}
	const want = `[{"merchant":"shop-42","transaction_id":"pay-17","amount_cents":4999}]`
	if string(wire) != want {
		t.Fatalf("receipt = %s, want %s", wire, want)
	}
}

func TestBatchRejectsInvalidPaymentAndCancellation(t *testing.T) {
	valid := settlement.Payment{Merchant: "shop", Reference: "pay", AmountCents: 25}
	invalid := valid
	invalid.AmountCents = -1
	if receipts, err := settlement.Batch(context.Background(), []settlement.Payment{valid, invalid}); err == nil || receipts != nil {
		t.Fatalf("invalid batch returned %v, %v; want no receipts and an error", receipts, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := settlement.Batch(ctx, []settlement.Payment{valid}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled batch error = %v, want context.Canceled", err)
	}
}
