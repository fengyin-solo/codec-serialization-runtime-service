package runtimeops

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sync"
)

type Validator interface {
	Validate([]byte) error
}

type PrefixValidator struct{ Prefix []byte }

func (v *PrefixValidator) Validate(payload []byte) error {
	if !bytes.HasPrefix(payload, v.Prefix) {
		return fmt.Errorf("payload does not start with required prefix")
	}
	return nil
}

func NewPrefixValidator(prefix []byte) Validator {
	if len(prefix) == 0 {
		var validator *PrefixValidator
		return validator
	}
	return &PrefixValidator{Prefix: append([]byte(nil), prefix...)}
}

// TemporaryError preserves whether an adapter failure may be retried.
type TemporaryError struct {
	Err       error
	Temporary bool
}

func (e *TemporaryError) Error() string { return e.Err.Error() }
func (e *TemporaryError) Unwrap() error { return e.Err }

func IsTemporary(err error) bool {
	var target *TemporaryError
	return errors.As(err, &target) && target.Temporary
}

type Call func(context.Context, []byte) ([]byte, error)

func Invoke(ctx context.Context, payload []byte, call Call) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return call(ctx, append([]byte(nil), payload...))
}

func Retry(ctx context.Context, attempts int, payload []byte, call Call) ([]byte, int, error) {
	if attempts < 1 {
		attempts = 1
	}
	var last error
	for i := 1; i <= attempts; i++ {
		if err := ctx.Err(); err != nil {
			return nil, i - 1, err
		}
		out, err := Invoke(ctx, payload, call)
		if err == nil {
			return out, i, nil
		}
		last = err
		if !IsTemporary(err) {
			return nil, i, err
		}
	}
	return nil, attempts, last
}

type BatchItem struct {
	Index   int
	Payload []byte
}

type BatchResult struct {
	Index int
	Data  []byte
	Err   error
}

func FanOut(ctx context.Context, items []BatchItem, workers int, call Call) []BatchResult {
	if workers < 1 {
		workers = 1
	}
	jobs := make(chan BatchItem)
	results := make(chan BatchResult, len(items))
	var wg sync.WaitGroup
	worker := func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case item, ok := <-jobs:
				if !ok {
					return
				}
				data, err := Invoke(ctx, item.Payload, call)
				select {
				case results <- BatchResult{Index: item.Index, Data: data, Err: err}:
				case <-ctx.Done():
					return
				}
			}
		}
	}
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go worker()
	}
	go func() {
		defer close(jobs)
		for _, item := range items {
			select {
			case jobs <- BatchItem{Index: item.Index, Payload: append([]byte(nil), item.Payload...)}:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() {
		wg.Wait()
		close(results)
	}()
	out := make([]BatchResult, 0, len(items))
	for result := range results {
		out = append(out, result)
	}
	return out
}

type Document struct {
	Name   string
	Fields map[string]string
	Ready  bool
}

func BuildDocument(name string, fields map[string]string, build func(*Document) error) (doc *Document, err error) {
	candidate := &Document{Name: name, Fields: make(map[string]string, len(fields))}
	for key, value := range fields {
		candidate.Fields[key] = value
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			doc = nil
			err = fmt.Errorf("document build panic: %v", recovered)
		}
	}()
	if err := build(candidate); err != nil {
		return nil, err
	}
	candidate.Ready = true
	return candidate, nil
}

type Lease struct {
	Identity string
	Payload  []byte
}

type LeasePool struct{ pool sync.Pool }

func NewLeasePool() *LeasePool {
	p := &LeasePool{}
	p.pool.New = func() any { return &Lease{} }
	return p
}

func (p *LeasePool) Acquire(identity string, payload []byte) *Lease {
	lease := p.pool.Get().(*Lease)
	lease.Identity = identity
	lease.Payload = append(lease.Payload[:0], payload...)
	return lease
}

func (p *LeasePool) Snapshot(lease *Lease) Lease {
	return Lease{Identity: lease.Identity, Payload: append([]byte(nil), lease.Payload...)}
}

func (p *LeasePool) Release(lease *Lease) {
	lease.Identity = ""
	lease.Payload = lease.Payload[:0]
	p.pool.Put(lease)
}
