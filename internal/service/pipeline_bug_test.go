package service

import (
	"sync"
	"testing"

	"codecs/internal/store"
)

func TestPublishedVersionKeepsImmutablePayloadSnapshot(t *testing.T) {
	data := store.NewPipelineStore()
	svc := NewPipelineService(data)
	buffer := []byte("version-one")
	svc.PublishVersion("schema", buffer, 1, "ready")
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 1000; i++ {
			buffer[0] = byte('a' + i%20)
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 1000; i++ {
			entry, _ := svc.Entry("schema")
			_ = entry.Payload[0]
		}
	}()
	close(start)
	wg.Wait()
	again, _ := svc.Entry("schema")
	if got := string(again.Payload); got != "version-one" {
		t.Fatalf("published schema payload changed through shared buffers: %q", got)
	}
}
