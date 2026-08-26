package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"codecs/internal/store"
)

func TestStoppedBatchReleasesWorkerPromptly(t *testing.T) {
	svc := NewPipelineService(store.NewPipelineStore())
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{}, 1)
	done := make(chan error, 1)
	go func() {
		_, err := svc.ConvertBatch(ctx, [][]byte{[]byte("slow")}, 1, func(callCtx context.Context, _ []byte) ([]byte, error) {
			started <- struct{}{}
			<-callCtx.Done()
			return nil, callCtx.Err()
		})
		done <- err
	}()
	<-started
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled batch returned %v", err)
		}
	case <-time.After(300 * time.Millisecond):
		t.Fatal("canceled batch left its worker running")
	}
}
