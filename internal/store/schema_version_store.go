package store

import (
	"codecs/internal/model"
)

func (s *MemoryStore) CreateSchemaVersion(v *model.SchemaVersion) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.schemaVersions {
		if exist.TypeID == v.TypeID && exist.Version == v.Version {
			return ErrConflict
		}
	}
	s.schemaVersions[v.ID] = v
	return nil
}

func (s *MemoryStore) GetSchemaVersion(id string) (*model.SchemaVersion, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.schemaVersions[id]
	if !ok {
		return nil, ErrNotFound
	}
	return v, nil
}

func (s *MemoryStore) ListSchemaVersions() []*model.SchemaVersion {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.SchemaVersion, 0, len(s.schemaVersions))
	for _, v := range s.schemaVersions {
		list = append(list, v)
	}
	return list
}

func (s *MemoryStore) UpdateSchemaVersion(v *model.SchemaVersion) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.schemaVersions[v.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.schemaVersions {
		if exist.ID != v.ID && exist.TypeID == v.TypeID && exist.Version == v.Version {
			return ErrConflict
		}
	}
	s.schemaVersions[v.ID] = v
	return nil
}

func (s *MemoryStore) DeleteSchemaVersion(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.schemaVersions[id]; !ok {
		return ErrNotFound
	}
	delete(s.schemaVersions, id)
	return nil
}

func (s *MemoryStore) GetSchemaVersionByTypeAndVersion(typeID, version string) (*model.SchemaVersion, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, v := range s.schemaVersions {
		if v.TypeID == typeID && v.Version == version {
			return v, nil
		}
	}
	return nil, ErrNotFound
}
