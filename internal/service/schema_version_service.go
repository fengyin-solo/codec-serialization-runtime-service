package service

import (
	"sort"
	"time"

	"codecs/internal/model"
	"codecs/internal/store"
	"codecs/pkg/idgen"
)

func (s *Service) CreateSchemaVersion(input model.SchemaVersion) (*model.SchemaVersion, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetTypeRegistry(input.TypeID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("type_id", "TypeRegistry 不存在")
		}
		return nil, err
	}
	v := &model.SchemaVersion{
		ID:         idgen.Hex(),
		TypeID:     input.TypeID,
		Version:    input.Version,
		SchemaJSON: input.SchemaJSON,
		ChangeLog:  input.ChangeLog,
		CreatedAt:  time.Now(),
	}
	if err := s.store.CreateSchemaVersion(v); err != nil {
		return nil, err
	}
	return v, nil
}

func (s *Service) GetSchemaVersion(id string) (*model.SchemaVersion, error) {
	return s.store.GetSchemaVersion(id)
}

func (s *Service) ListSchemaVersions(filter model.SchemaVersionFilter, page, size int) ([]*model.SchemaVersion, int, error) {
	all := s.store.ListSchemaVersions()
	matched := make([]*model.SchemaVersion, 0, len(all))
	for _, v := range all {
		if filter.Match(v) {
			matched = append(matched, v)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.SchemaVersion{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateSchemaVersion(id string, input model.SchemaVersion) (*model.SchemaVersion, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	v, err := s.store.GetSchemaVersion(id)
	if err != nil {
		return nil, err
	}
	if input.TypeID != v.TypeID {
		if _, err := s.store.GetTypeRegistry(input.TypeID); err != nil {
			if err == store.ErrNotFound {
				return nil, model.NewValidationError("type_id", "TypeRegistry 不存在")
			}
			return nil, err
		}
	}
	v.TypeID = input.TypeID
	v.Version = input.Version
	v.SchemaJSON = input.SchemaJSON
	v.ChangeLog = input.ChangeLog
	if err := s.store.UpdateSchemaVersion(v); err != nil {
		return nil, err
	}
	return v, nil
}

func (s *Service) DeleteSchemaVersion(id string) error {
	return s.store.DeleteSchemaVersion(id)
}
