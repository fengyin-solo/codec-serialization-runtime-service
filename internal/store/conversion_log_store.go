package store

import (
	"codecs/internal/model"
)

func (s *MemoryStore) CreateConversionLog(c *model.ConversionLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.conversionLogs[c.ID] = c
	return nil
}

func (s *MemoryStore) GetConversionLog(id string) (*model.ConversionLog, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.conversionLogs[id]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) ListConversionLogs() []*model.ConversionLog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ConversionLog, 0, len(s.conversionLogs))
	for _, c := range s.conversionLogs {
		list = append(list, c)
	}
	return list
}

func (s *MemoryStore) UpdateConversionLog(c *model.ConversionLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.conversionLogs[c.ID]; !ok {
		return ErrNotFound
	}
	s.conversionLogs[c.ID] = c
	return nil
}

func (s *MemoryStore) DeleteConversionLog(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.conversionLogs[id]; !ok {
		return ErrNotFound
	}
	delete(s.conversionLogs, id)
	return nil
}
