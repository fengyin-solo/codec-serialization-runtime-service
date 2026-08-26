package service

import (
	"sort"
	"time"

	"codecs/internal/model"
	"codecs/internal/store"
	"codecs/pkg/idgen"
)

func (s *Service) CreateConversionLog(input model.ConversionLog) (*model.ConversionLog, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCodec(input.FromCodecID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("from_codec_id", "来源 Codec 不存在")
		}
		return nil, err
	}
	if _, err := s.store.GetCodec(input.ToCodecID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("to_codec_id", "目标 Codec 不存在")
		}
		return nil, err
	}
	if _, err := s.store.GetTypeRegistry(input.TypeID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("type_id", "TypeRegistry 不存在")
		}
		return nil, err
	}
	c := &model.ConversionLog{
		ID:          idgen.Hex(),
		FromCodecID: input.FromCodecID,
		ToCodecID:   input.ToCodecID,
		TypeID:      input.TypeID,
		Status:      input.Status,
		DurationMs:  input.DurationMs,
		ErrorMsg:    input.ErrorMsg,
		ConvertedAt: time.Now(),
	}
	if c.Status == "" {
		c.Status = model.RecordStatusSuccess
	}
	if err := s.store.CreateConversionLog(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetConversionLog(id string) (*model.ConversionLog, error) {
	return s.store.GetConversionLog(id)
}

func (s *Service) ListConversionLogs(filter model.ConversionLogFilter, page, size int) ([]*model.ConversionLog, int, error) {
	all := s.store.ListConversionLogs()
	matched := make([]*model.ConversionLog, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].ConvertedAt.After(matched[j].ConvertedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.ConversionLog{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateConversionLog(id string, input model.ConversionLog) (*model.ConversionLog, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	c, err := s.store.GetConversionLog(id)
	if err != nil {
		return nil, err
	}
	if input.FromCodecID != c.FromCodecID {
		if _, err := s.store.GetCodec(input.FromCodecID); err != nil {
			if err == store.ErrNotFound {
				return nil, model.NewValidationError("from_codec_id", "来源 Codec 不存在")
			}
			return nil, err
		}
	}
	if input.ToCodecID != c.ToCodecID {
		if _, err := s.store.GetCodec(input.ToCodecID); err != nil {
			if err == store.ErrNotFound {
				return nil, model.NewValidationError("to_codec_id", "目标 Codec 不存在")
			}
			return nil, err
		}
	}
	c.FromCodecID = input.FromCodecID
	c.ToCodecID = input.ToCodecID
	c.TypeID = input.TypeID
	c.Status = input.Status
	c.DurationMs = input.DurationMs
	c.ErrorMsg = input.ErrorMsg
	if err := s.store.UpdateConversionLog(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) DeleteConversionLog(id string) error {
	return s.store.DeleteConversionLog(id)
}
