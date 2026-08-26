package store

import (
	"codecs/internal/model"
)

func (s *MemoryStore) CreateCodec(c *model.Codec) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.codecs {
		if exist.Name == c.Name && exist.Format == c.Format && exist.Version == c.Version {
			return ErrConflict
		}
	}
	s.codecs[c.ID] = c
	return nil
}

func (s *MemoryStore) GetCodec(id string) (*model.Codec, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.codecs[id]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) ListCodecs() []*model.Codec {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Codec, 0, len(s.codecs))
	for _, c := range s.codecs {
		list = append(list, c)
	}
	return list
}

func (s *MemoryStore) UpdateCodec(c *model.Codec) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.codecs[c.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.codecs {
		if exist.ID != c.ID && exist.Name == c.Name && exist.Format == c.Format && exist.Version == c.Version {
			return ErrConflict
		}
	}
	s.codecs[c.ID] = c
	return nil
}

func (s *MemoryStore) DeleteCodec(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.codecs[id]; !ok {
		return ErrNotFound
	}
	delete(s.codecs, id)
	return nil
}
