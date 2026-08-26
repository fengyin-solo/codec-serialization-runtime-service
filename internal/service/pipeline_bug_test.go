package service

import (
	"context"
	"errors"
	"testing"

	"codecs/internal/runtimeops"
	"codecs/internal/store"
)

func TestWrappedTemporaryAdapterErrorStillRetriesOnce(t *testing.T) {
	data := store.NewPipelineStore()
	svc := NewPipelineService(data)
	transient := errors.New("adapter busy")
	calls := 0
	out, used, err := svc.ConvertWithRetry(context.Background(), "wrapped", []byte("payload"), 3,
		func(context.Context, []byte) ([]byte, error) {
			calls++
			if calls == 1 {
				return nil, &runtimeops.TemporaryError{Err: transient, Temporary: true}
			}
			return []byte("encoded"), nil
		})
	if err != nil || used != 2 || calls != 2 || string(out) != "encoded" {
		t.Fatalf("wrapped temporary failure returned out=%q used=%d calls=%d err=%v", out, used, calls, err)
	}
	if data.EffectCount("wrapped") != 1 {
		t.Fatalf("successful retry applied %d side effects, want 1", data.EffectCount("wrapped"))
	}
}
