package service

import (
	"testing"

	"codecs/internal/store"
)

func TestDelayedOlderVersionCannotOverwriteReadySchema(t *testing.T) {
	data := store.NewPipelineStore()
	svc := NewPipelineService(data)
	svc.PublishVersion("schema", []byte("new"), 2, "ready")
	svc.PublishVersion("schema", []byte("old"), 1, "processing")
	entry, _ := svc.Entry("schema")
	if entry.Version != 2 || entry.State != "ready" || string(entry.Payload) != "new" {
		t.Fatalf("delayed old update replaced ready schema: version=%d state=%q payload=%q", entry.Version, entry.State, entry.Payload)
	}
}
