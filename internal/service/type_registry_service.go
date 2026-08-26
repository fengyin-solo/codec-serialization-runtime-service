package service

import (
	"sort"
	"time"

	"codecs/internal/model"
	"codecs/internal/store"
	"codecs/pkg/idgen"
)

func (s *Service) CreateTypeRegistry(input model.TypeRegistry) (*model.TypeRegistry, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCodec(input.CodecID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("codec_id", "指定的 Codec 不存在")
		}
		return nil, err
	}
	t := &model.TypeRegistry{
		ID:           idgen.Hex(),
		Name:         input.Name,
		GoType:       input.GoType,
		CodecID:      input.CodecID,
		SchemaJSON:   input.SchemaJSON,
		RegisteredAt: time.Now(),
	}
	if err := s.store.CreateTypeRegistry(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) GetTypeRegistry(id string) (*model.TypeRegistry, error) {
	return s.store.GetTypeRegistry(id)
}

func (s *Service) ListTypeRegistries(filter model.TypeRegistryFilter, page, size int) ([]*model.TypeRegistry, int, error) {
	all := s.store.ListTypeRegistries()
	matched := make([]*model.TypeRegistry, 0, len(all))
	for _, t := range all {
		if filter.Match(t) {
			matched = append(matched, t)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].RegisteredAt.After(matched[j].RegisteredAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.TypeRegistry{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateTypeRegistry(id string, input model.TypeRegistry) (*model.TypeRegistry, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	t, err := s.store.GetTypeRegistry(id)
	if err != nil {
		return nil, err
	}
	if input.CodecID != t.CodecID {
		if _, err := s.store.GetCodec(input.CodecID); err != nil {
			if err == store.ErrNotFound {
				return nil, model.NewValidationError("codec_id", "指定的 Codec 不存在")
			}
			return nil, err
		}
	}
	t.Name = input.Name
	t.GoType = input.GoType
	t.CodecID = input.CodecID
	t.SchemaJSON = input.SchemaJSON
	if err := s.store.UpdateTypeRegistry(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) DeleteTypeRegistry(id string) error {
	return s.store.DeleteTypeRegistry(id)
}

func (s *Service) BatchRegisterTypeRegistry(inputs []model.TypeRegistry) (int, error) {
	items := make([]*model.TypeRegistry, 0, len(inputs))
	for _, input := range inputs {
		if err := input.Validate(); err != nil {
			return 0, err
		}
		if _, err := s.store.GetCodec(input.CodecID); err != nil {
			if err == store.ErrNotFound {
				return 0, model.NewValidationError("codec_id", "指定的 Codec 不存在")
			}
			return 0, err
		}
		items = append(items, &model.TypeRegistry{
			ID:           idgen.Hex(),
			Name:         input.Name,
			GoType:       input.GoType,
			CodecID:      input.CodecID,
			SchemaJSON:   input.SchemaJSON,
			RegisteredAt: time.Now(),
		})
	}
	if err := s.store.BatchCreateTypeRegistry(items); err != nil {
		return 0, err
	}
	return len(items), nil
}
