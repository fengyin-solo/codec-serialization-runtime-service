package store

import (
	"codecs/internal/model"
)

func (s *MemoryStore) CreateEncodeRecord(e *model.EncodeRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.encodeRecords[e.ID] = e
	return nil
}

func (s *MemoryStore) GetEncodeRecord(id string) (*model.EncodeRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.encodeRecords[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}

func (s *MemoryStore) ListEncodeRecords() []*model.EncodeRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.EncodeRecord, 0, len(s.encodeRecords))
	for _, e := range s.encodeRecords {
		list = append(list, e)
	}
	return list
}

func (s *MemoryStore) UpdateEncodeRecord(e *model.EncodeRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.encodeRecords[e.ID]; !ok {
		return ErrNotFound
	}
	s.encodeRecords[e.ID] = e
	return nil
}

func (s *MemoryStore) DeleteEncodeRecord(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.encodeRecords[id]; !ok {
		return ErrNotFound
	}
	delete(s.encodeRecords, id)
	return nil
}

func (s *MemoryStore) BatchDeleteEncodeRecords(ids []string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	deleted := 0
	for _, id := range ids {
		if _, ok := s.encodeRecords[id]; ok {
			delete(s.encodeRecords, id)
			deleted++
		}
	}
	return deleted, nil
}
