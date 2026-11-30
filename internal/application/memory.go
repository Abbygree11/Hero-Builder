package application

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"sync"
)

type receipt struct {
	hash   [32]byte
	result Record
}

type entry struct {
	owner    string
	current  Record
	receipts map[string]receipt
}

// MemoryStore is process-local and deliberately not durable.
type MemoryStore struct {
	mu      sync.Mutex
	entries map[string]*entry
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{entries: make(map[string]*entry)}
}

func copyRecord(r Record) Record {
	r.Data = bytes.Clone(r.Data)
	return r
}

func (e *entry) replay(op Operation) (Record, bool, error) {
	r, ok := e.receipts[op.ID]
	if !ok {
		return Record{}, false, nil
	}
	if r.hash != op.Hash {
		return Record{}, true, ErrOperationReuse
	}
	return copyRecord(r.result), true, nil
}

func (m *MemoryStore) Create(ctx context.Context, owner, id string, op Operation, data []byte) (Record, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return Record{}, err
	}
	if e := m.entries[id]; e != nil {
		if e.owner == owner {
			if r, ok, err := e.replay(op); ok {
				return r, err
			}
		}
		return Record{}, ErrExists
	}
	r := Record{Revision: 1, Data: bytes.Clone(data)}
	m.entries[id] = &entry{owner: owner, current: r, receipts: map[string]receipt{op.ID: {hash: op.Hash, result: r}}}
	return copyRecord(r), nil
}

func (m *MemoryStore) Load(ctx context.Context, owner, id string) (Record, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return Record{}, err
	}
	e := m.entries[id]
	if e == nil || e.owner != owner {
		return Record{}, ErrNotFound
	}
	return copyRecord(e.current), nil
}

func (m *MemoryStore) Execute(ctx context.Context, owner, id string, op Operation, apply func([]byte) ([]byte, error)) (Record, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return Record{}, err
	}
	e := m.entries[id]
	if e == nil || e.owner != owner {
		return Record{}, ErrNotFound
	}
	if r, ok, err := e.replay(op); ok {
		return r, err
	}
	if e.current.Revision != op.ExpectedRevision {
		return Record{}, Conflict{Revision: e.current.Revision}
	}
	if e.current.Revision == math.MaxInt64 {
		return Record{}, fmt.Errorf("revision exhausted")
	}
	next, err := apply(bytes.Clone(e.current.Data))
	if err != nil {
		return Record{}, err
	}
	if err := ctx.Err(); err != nil {
		return Record{}, err
	}
	r := Record{Revision: e.current.Revision + 1, Data: bytes.Clone(next)}
	e.current = r
	e.receipts[op.ID] = receipt{hash: op.Hash, result: r}
	return copyRecord(r), nil
}
