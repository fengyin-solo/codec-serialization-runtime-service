package store

import (
	"sync"

	"codecs/internal/model"
)

type MemoryStore struct {
	mu              sync.RWMutex
	codecs          map[string]*model.Codec
	typeRegistries  map[string]*model.TypeRegistry
	encodeRecords   map[string]*model.EncodeRecord
	decodeRecords   map[string]*model.DecodeRecord
	schemaVersions  map[string]*model.SchemaVersion
	conversionLogs  map[string]*model.ConversionLog
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		codecs:         make(map[string]*model.Codec),
		typeRegistries: make(map[string]*model.TypeRegistry),
		encodeRecords:  make(map[string]*model.EncodeRecord),
		decodeRecords:  make(map[string]*model.DecodeRecord),
		schemaVersions: make(map[string]*model.SchemaVersion),
		conversionLogs: make(map[string]*model.ConversionLog),
	}
}

var _ Store = (*MemoryStore)(nil)
