package service

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"codecs/internal/runtimeops"
	"codecs/internal/store"
)

type PipelineService struct {
	store *store.PipelineStore
	pool  *runtimeops.LeasePool
}

func NewPipelineService(data *store.PipelineStore) *PipelineService {
	return &PipelineService{store: data, pool: runtimeops.NewLeasePool()}
}

func (s *PipelineService) Convert(ctx context.Context, key string, payload []byte, call runtimeops.Call) ([]byte, error) {
	out, err := runtimeops.Invoke(ctx, payload, call)
	if err != nil {
		return nil, err
	}
	s.store.Put(store.PipelineEntry{Key: key, Payload: out, State: "ready", Version: 1})
	return append([]byte(nil), out...), nil
}

func (s *PipelineService) ConvertValidated(ctx context.Context, key string, payload []byte, validator runtimeops.Validator, call runtimeops.Call) ([]byte, error) {
	if validator != nil {
		if err := validator.Validate(payload); err != nil {
			return nil, err
		}
	}
	return s.Convert(ctx, key, payload, call)
}

func (s *PipelineService) ConvertWithRetry(ctx context.Context, key string, payload []byte, attempts int, call runtimeops.Call) ([]byte, int, error) {
	out, used, err := runtimeops.Retry(ctx, attempts, payload, call)
	if err != nil {
		return nil, used, err
	}
	err = s.store.ApplyOnce(key, func() error {
		s.store.Put(store.PipelineEntry{Key: key, Payload: out, State: "ready", Version: uint64(used)})
		return nil
	})
	return append([]byte(nil), out...), used, err
}

func (s *PipelineService) ConvertBatch(ctx context.Context, payloads [][]byte, workers int, call runtimeops.Call) ([][]byte, error) {
	items := make([]runtimeops.BatchItem, len(payloads))
	for i, payload := range payloads {
		items[i] = runtimeops.BatchItem{Index: i, Payload: append([]byte(nil), payload...)}
	}
	results := runtimeops.FanOut(ctx, items, workers, call)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(results) != len(payloads) {
		return nil, fmt.Errorf("batch stopped after %d of %d results", len(results), len(payloads))
	}
	sort.Slice(results, func(i, j int) bool { return results[i].Index < results[j].Index })
	out := make([][]byte, len(results))
	for i, result := range results {
		if result.Err != nil {
			return nil, result.Err
		}
		out[i] = append([]byte(nil), result.Data...)
	}
	return out, nil
}

func (s *PipelineService) BuildSchema(name string, fields map[string]string, build func(*runtimeops.Document) error) error {
	doc, err := runtimeops.BuildDocument(name, fields, build)
	if err != nil {
		return err
	}
	s.store.PublishDocument(*doc)
	return nil
}

func (s *PipelineService) Submit(identity, key string, payload []byte, consume func(runtimeops.Lease)) {
	lease := s.pool.Acquire(identity, payload)
	snapshot := s.pool.Snapshot(lease)
	s.pool.Release(lease)
	consume(snapshot)
	s.store.Put(store.PipelineEntry{Key: key, Payload: snapshot.Payload, State: snapshot.Identity, Version: 1})
}

func (s *PipelineService) PublishVersion(key string, payload []byte, version uint64, state string) {
	s.store.Put(store.PipelineEntry{Key: key, Payload: payload, Version: version, State: state})
}

func (s *PipelineService) Entry(key string) (store.PipelineEntry, bool) {
	return s.store.Get(key)
}

func (s *PipelineService) ParallelSnapshot(update func(), inspect func(map[string]store.PipelineEntry)) {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); update() }()
	go func() { defer wg.Done(); inspect(s.store.Snapshot()) }()
	wg.Wait()
}
