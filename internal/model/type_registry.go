package model

import (
	"strings"
	"time"
)

type TypeRegistry struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	GoType       string    `json:"go_type"`
	CodecID      string    `json:"codec_id"`
	SchemaJSON   string    `json:"schema_json"`
	RegisteredAt time.Time `json:"registered_at"`
}

func (t *TypeRegistry) Validate() error {
	t.Name = strings.TrimSpace(t.Name)
	t.GoType = strings.TrimSpace(t.GoType)
	t.CodecID = strings.TrimSpace(t.CodecID)
	if t.Name == "" {
		return NewValidationError("name", "类型名称不能为空")
	}
	if t.GoType == "" {
		return NewValidationError("go_type", "Go 类型不能为空")
	}
	if t.CodecID == "" {
		return NewValidationError("codec_id", "CodecID 不能为空")
	}
	return nil
}

type TypeRegistryFilter struct {
	CodecID string
	Keyword string
}

func (f TypeRegistryFilter) Match(t *TypeRegistry) bool {
	if f.CodecID != "" && t.CodecID != f.CodecID {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(t.Name), k) &&
			!strings.Contains(strings.ToLower(t.GoType), k) {
			return false
		}
	}
	return true
}
