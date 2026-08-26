package store

import (
	"sync"

	"codecs/internal/runtimeops"
)

type PipelineEntry struct {
	Key     string
	Payload []byte
	State   string
	Version uint64
}

type PipelineStore struct {
	mu        sync.RWMutex
	entries   map[string]PipelineEntry
	documents map[string]runtimeops.Document
	effects   map[string]int
}

func NewPipelineStore() *PipelineStore {
	return &PipelineStore{
		entries:   make(map[string]PipelineEntry),
		documents: make(map[string]runtimeops.Document),
		effects:   make(map[string]int),
	}
}

func cloneEntry(entry PipelineEntry) PipelineEntry {
	entry.Payload = append([]byte(nil), entry.Payload...)
	return entry
}

func (s *PipelineStore) Put(entry PipelineEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// 版本单调递增：只有更高版本才能覆盖现值。
	// 这可以防止迟到的旧回调（例如某版本 processing 完成回调晚于
	// 新版本 ready 回调到达）把状态和内容回退到旧版本。
	// 相等版本视为重复回调，直接忽略。
	current, exists := s.entries[entry.Key]
	if exists && current.Version >= entry.Version {
		return
	}
	s.entries[entry.Key] = cloneEntry(entry)
}

func (s *PipelineStore) Get(key string) (PipelineEntry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.entries[key]
	return cloneEntry(entry), ok
}

func (s *PipelineStore) Snapshot() map[string]PipelineEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]PipelineEntry, len(s.entries))
	for key, entry := range s.entries {
		out[key] = cloneEntry(entry)
	}
	return out
}

func cloneDocument(doc runtimeops.Document) runtimeops.Document {
	doc.Fields = make(map[string]string, len(doc.Fields))
	for key, value := range doc.Fields {
		doc.Fields[key] = value
	}
	return doc
}

func (s *PipelineStore) PublishDocument(doc runtimeops.Document) {
	if !doc.Ready {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.documents[doc.Name] = cloneDocument(doc)
}

func (s *PipelineStore) Document(name string) (runtimeops.Document, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	doc, ok := s.documents[name]
	return cloneDocument(doc), ok
}

func (s *PipelineStore) ApplyOnce(key string, apply func() error) error {
	s.mu.RLock()
	alreadyApplied := s.effects[key] > 0
	s.mu.RUnlock()
	if alreadyApplied {
		return nil
	}
	if err := apply(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.effects[key] == 0 {
		s.effects[key] = 1
	}
	return nil
}

func (s *PipelineStore) EffectCount(key string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.effects[key]
}
