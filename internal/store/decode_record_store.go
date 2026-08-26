package store

import (
	"codecs/internal/model"
)

func (s *MemoryStore) CreateDecodeRecord(d *model.DecodeRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.decodeRecords[d.ID] = d
	return nil
}

func (s *MemoryStore) GetDecodeRecord(id string) (*model.DecodeRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.decodeRecords[id]
	if !ok {
		return nil, ErrNotFound
	}
	return d, nil
}

func (s *MemoryStore) ListDecodeRecords() []*model.DecodeRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.DecodeRecord, 0, len(s.decodeRecords))
	for _, d := range s.decodeRecords {
		list = append(list, d)
	}
	return list
}

func (s *MemoryStore) UpdateDecodeRecord(d *model.DecodeRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.decodeRecords[d.ID]; !ok {
		return ErrNotFound
	}
	s.decodeRecords[d.ID] = d
	return nil
}

func (s *MemoryStore) DeleteDecodeRecord(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.decodeRecords[id]; !ok {
		return ErrNotFound
	}
	delete(s.decodeRecords, id)
	return nil
}

func (s *MemoryStore) BatchDeleteDecodeRecords(ids []string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	deleted := 0
	for _, id := range ids {
		if _, ok := s.decodeRecords[id]; ok {
			delete(s.decodeRecords, id)
			deleted++
		}
	}
	return deleted, nil
}
