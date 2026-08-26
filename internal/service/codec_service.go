package service

import (
	"sort"
	"time"

	"codecs/internal/model"
	"codecs/pkg/idgen"
)

func (s *Service) CreateCodec(input model.Codec) (*model.Codec, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	c := &model.Codec{
		ID:          idgen.Hex(),
		Name:        input.Name,
		Format:      input.Format,
		Version:     input.Version,
		Description: input.Description,
		Status:      input.Status,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if c.Status == "" {
		c.Status = model.CodecStatusActive
	}
	if err := s.store.CreateCodec(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetCodec(id string) (*model.Codec, error) {
	return s.store.GetCodec(id)
}

func (s *Service) ListCodecs(filter model.CodecFilter, page, size int) ([]*model.Codec, int, error) {
	all := s.store.ListCodecs()
	matched := make([]*model.Codec, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Codec{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateCodec(id string, input model.Codec) (*model.Codec, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	c, err := s.store.GetCodec(id)
	if err != nil {
		return nil, err
	}
	if input.Status != "" && input.Status != c.Status {
		if !model.CodecCanTransition(c.Status, input.Status) {
			return nil, model.NewValidationError("status", "非法的状态流转")
		}
		c.Status = input.Status
	}
	c.Name = input.Name
	c.Format = input.Format
	c.Version = input.Version
	c.Description = input.Description
	c.UpdatedAt = time.Now()
	if err := s.store.UpdateCodec(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) DeleteCodec(id string) error {
	return s.store.DeleteCodec(id)
}
