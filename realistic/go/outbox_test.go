package outbox

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestDispatchRetriesFailedRecordAfterSuccessfulPrefix(t *testing.T) {
	outbox := New()
	for _, key := range []string{"one", "two", "three"} {
		if _, err := outbox.Append(context.Background(), key, "payload-"+key); err != nil {
			t.Fatal(err)
		}
	}
	failure := errors.New("temporary sink failure")
	attempts := make(map[string]int)
	var firstPass []string
	processed, err := outbox.Dispatch(context.Background(), 3, func(_ context.Context, record Record) error {
		attempts[record.Key]++
		firstPass = append(firstPass, record.Key)
		if record.Key == "two" {
			return failure
		}
		return nil
	})
	if processed != 1 || !errors.Is(err, failure) {
		t.Fatalf("first dispatch = (%d, %v), want (1, wrapped sink failure)", processed, err)
	}
	if outbox.Checkpoint() != 1 {
		t.Fatalf("checkpoint after partial failure = %d, want 1", outbox.Checkpoint())
	}

	var retryPass []string
	processed, err = outbox.Dispatch(context.Background(), 3, func(_ context.Context, record Record) error {
		attempts[record.Key]++
		retryPass = append(retryPass, record.Key)
		return nil
	})
	if err != nil || processed != 2 {
		t.Fatalf("retry dispatch = (%d, %v), want (2, nil)", processed, err)
	}
	if !reflect.DeepEqual(firstPass, []string{"one", "two"}) || !reflect.DeepEqual(retryPass, []string{"two", "three"}) {
		t.Fatalf("dispatch order = first %v, retry %v", firstPass, retryPass)
	}
	if attempts["one"] != 1 || attempts["two"] != 2 || attempts["three"] != 1 {
		t.Fatalf("attempt counts = %v, want one:1 two:2 three:1", attempts)
	}
	if outbox.Checkpoint() != 3 {
		t.Fatalf("final checkpoint = %d, want 3", outbox.Checkpoint())
	}
}

func TestDispatchChecksCancellationBetweenRecords(t *testing.T) {
	outbox := New()
	for _, key := range []string{"one", "two"} {
		if _, err := outbox.Append(context.Background(), key, "body"); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	processed, err := outbox.Dispatch(ctx, 2, func(_ context.Context, record Record) error {
		if record.Key == "one" {
			cancel()
		}
		return nil
	})
	if processed != 1 || !errors.Is(err, context.Canceled) || outbox.Checkpoint() != 1 {
		t.Fatalf("canceled dispatch = (%d, %v), checkpoint %d", processed, err, outbox.Checkpoint())
	}
	processed, err = outbox.Dispatch(context.Background(), 2, func(_ context.Context, record Record) error {
		if record.Key != "two" {
			t.Fatalf("unexpected resumed record %q", record.Key)
		}
		return nil
	})
	if err != nil || processed != 1 || outbox.Checkpoint() != 2 {
		t.Fatalf("resumed dispatch = (%d, %v), checkpoint %d", processed, err, outbox.Checkpoint())
	}
}

func TestAppendIsIdempotentWithoutRepurposingKeys(t *testing.T) {
	outbox := New()
	first, err := outbox.Append(context.Background(), "event", "body")
	if err != nil {
		t.Fatal(err)
	}
	replay, err := outbox.Append(context.Background(), "event", "body")
	if err != nil || replay != first {
		t.Fatalf("same append = (%+v, %v), want original %+v", replay, err, first)
	}
	if _, err := outbox.Append(context.Background(), "event", "changed"); !errors.Is(err, ErrKeyConflict) {
		t.Fatalf("changed payload error = %v, want ErrKeyConflict", err)
	}
	processed, err := outbox.Dispatch(context.Background(), 1, func(context.Context, Record) error { return nil })
	if err != nil || processed != 1 {
		t.Fatalf("dispatch appended %d records: (%d, %v)", 1, processed, err)
	}
}
