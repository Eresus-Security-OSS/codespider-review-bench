package transfer

import (
	"context"
	"errors"
	"math"
)

type Account struct{ Cents int64 }

// Move debits and credits together; the caller owns the two distinct accounts.
func Move(ctx context.Context, from, to *Account, cents int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if cents <= 0 || from.Cents < cents {
		return errors.New("transfer cannot be applied")
	}
	from.Cents -= cents
	if to.Cents > math.MaxInt64-cents {
		return errors.New("credit would overflow")
	}
	to.Cents += cents
	return nil
}
