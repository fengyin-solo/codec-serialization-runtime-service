package model

import (
	"strings"
	"time"
)

type SchemaVersion struct {
	ID         string    `json:"id"`
	TypeID     string    `json:"type_id"`
	Version    string    `json:"version"`
	SchemaJSON string    `json:"schema_json"`
	ChangeLog  string    `json:"change_log"`
	CreatedAt  time.Time `json:"created_at"`
}

func (s *SchemaVersion) Validate() error {
	s.TypeID = strings.TrimSpace(s.TypeID)
	s.Version = strings.TrimSpace(s.Version)
	if s.TypeID == "" {
		return NewValidationError("type_id", "TypeID 不能为空")
	}
	if s.Version == "" {
		return NewValidationError("version", "版本号不能为空")
	}
	return nil
}

type SchemaVersionFilter struct {
	TypeID string
}

func (f SchemaVersionFilter) Match(s *SchemaVersion) bool {
	if f.TypeID != "" && s.TypeID != f.TypeID {
		return false
	}
	return true
}
