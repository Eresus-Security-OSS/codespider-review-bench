package outbox

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrInvalidRecord = errors.New("record key and payload are required")
	ErrKeyConflict   = errors.New("record key already has a different payload")
)

type Record struct {
	Sequence uint64
	Key      string
	Payload  string
}

type Outbox struct {
	mu          sync.Mutex
	dispatch    chan struct{}
	records     []Record
	keys        map[string]uint64
	checkpoint uint64
}

func New() *Outbox {
	dispatch := make(chan struct{}, 1)
	dispatch <- struct{}{}
	return &Outbox{dispatch: dispatch, keys: make(map[string]uint64)}
}

// Append is idempotent for a key and payload pair; keys cannot be repurposed.
func (o *Outbox) Append(ctx context.Context, key, payload string) (Record, error) {
	if err := ctx.Err(); err != nil {
		return Record{}, err
	}
	if key == "" || payload == "" {
		return Record{}, ErrInvalidRecord
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if sequence, ok := o.keys[key]; ok {
		record := o.records[sequence-1]
		if record.Payload != payload {
			return Record{}, ErrKeyConflict
		}
		return record, nil
	}
	record := Record{Sequence: uint64(len(o.records) + 1), Key: key, Payload: payload}
	o.records = append(o.records, record)
	o.keys[key] = record.Sequence
	return record, nil
}

func (o *Outbox) Checkpoint() uint64 {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.checkpoint
}
