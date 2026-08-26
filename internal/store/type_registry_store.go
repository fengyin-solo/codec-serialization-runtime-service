package store

import (
	"codecs/internal/model"
)

func (s *MemoryStore) CreateTypeRegistry(t *model.TypeRegistry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.typeRegistries {
		if exist.GoType == t.GoType {
			return ErrConflict
		}
	}
	s.typeRegistries[t.ID] = t
	return nil
}

func (s *MemoryStore) GetTypeRegistry(id string) (*model.TypeRegistry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.typeRegistries[id]
	if !ok {
		return nil, ErrNotFound
	}
	return t, nil
}

func (s *MemoryStore) ListTypeRegistries() []*model.TypeRegistry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.TypeRegistry, 0, len(s.typeRegistries))
	for _, t := range s.typeRegistries {
		list = append(list, t)
	}
	return list
}

func (s *MemoryStore) UpdateTypeRegistry(t *model.TypeRegistry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.typeRegistries[t.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.typeRegistries {
		if exist.ID != t.ID && exist.GoType == t.GoType {
			return ErrConflict
		}
	}
	s.typeRegistries[t.ID] = t
	return nil
}

func (s *MemoryStore) DeleteTypeRegistry(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.typeRegistries[id]; !ok {
		return ErrNotFound
	}
	delete(s.typeRegistries, id)
	return nil
}

func (s *MemoryStore) GetTypeRegistryByGoType(goType string) (*model.TypeRegistry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, t := range s.typeRegistries {
		if t.GoType == goType {
			return t, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) BatchCreateTypeRegistry(items []*model.TypeRegistry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range items {
		for _, exist := range s.typeRegistries {
			if exist.GoType == t.GoType {
				return ErrConflict
			}
		}
	}
	for _, t := range items {
		s.typeRegistries[t.ID] = t
	}
	return nil
}
