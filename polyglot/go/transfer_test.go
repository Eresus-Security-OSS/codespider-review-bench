package transfer

import (
	"context"
	"errors"
	"math"
	"testing"
)

func TestRejectedTransferDoesNotMutateEitherAccount(t *testing.T) {
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	for _, tc := range []struct {
		name string
		ctx  context.Context
		to   int64
	}{
		{"overflow", context.Background(), math.MaxInt64},
		{"canceled", canceled, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			from, to := Account{7}, Account{tc.to}
			err := Move(tc.ctx, &from, &to, 4)
			if err == nil || (tc.name == "canceled" && !errors.Is(err, context.Canceled)) {
				t.Fatalf("wrong error: %v", err)
			}
			if from.Cents != 7 || to.Cents != tc.to {
				t.Fatalf("rejected transfer mutated accounts: from=%d to=%d", from.Cents, to.Cents)
			}
		})
	}
}
