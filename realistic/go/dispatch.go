package outbox

import (
	"context"
	"errors"
	"fmt"
)

var (
	ErrInvalidWindow = errors.New("dispatch window must be positive")
	ErrMissingApply  = errors.New("dispatch handler is required")
)

// Dispatch applies a bounded ordered window and checkpoints only successful records.
// A successful handler may be replayed if the process stops before its checkpoint.
func (o *Outbox) Dispatch(ctx context.Context, window int, apply func(context.Context, Record) error) (int, error) {
	if window <= 0 {
		return 0, ErrInvalidWindow
	}
	if apply == nil {
		return 0, ErrMissingApply
	}
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case <-o.dispatch:
	}
	defer func() { o.dispatch <- struct{}{} }()
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	o.mu.Lock()
	start := int(o.checkpoint)
	end := len(o.records)
	if window < end-start {
		end = start + window
	}
	pending := o.records[start:end]
	o.mu.Unlock()

	processed := 0
	for _, record := range pending {
		if err := ctx.Err(); err != nil {
			return processed, err
		}
		if err := apply(ctx, record); err != nil {
			return processed, fmt.Errorf("apply record %d: %w", record.Sequence, err)
		}
		o.mu.Lock()
		o.checkpoint = record.Sequence + 1
		o.mu.Unlock()
		processed++
	}
	return processed, nil
}
