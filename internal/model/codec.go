package model

import (
	"strings"
	"time"
)

const (
	CodecFormatJSON    = "json"
	CodecFormatXML     = "xml"
	CodecFormatYAML    = "yaml"
	CodecFormatMsgpack = "msgpack"
	CodecFormatProto   = "proto"
)

const (
	CodecStatusActive     = "active"
	CodecStatusDeprecated = "deprecated"
)

var codecTransitions = map[string]map[string]bool{
	CodecStatusActive:     {CodecStatusDeprecated: true},
	CodecStatusDeprecated: {},
}

func CodecCanTransition(from, to string) bool {
	if m, ok := codecTransitions[from]; ok {
		return m[to]
	}
	return false
}

var validCodecFormats = map[string]bool{
	CodecFormatJSON: true, CodecFormatXML: true, CodecFormatYAML: true,
	CodecFormatMsgpack: true, CodecFormatProto: true,
}

type Codec struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Format      string    `json:"format"`
	Version     string    `json:"version"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (c *Codec) Validate() error {
	c.Name = strings.TrimSpace(c.Name)
	c.Format = strings.TrimSpace(c.Format)
	c.Version = strings.TrimSpace(c.Version)
	if c.Name == "" {
		return NewValidationError("name", "编码器名称不能为空")
	}
	if c.Format == "" {
		return NewValidationError("format", "格式不能为空")
	}
	if !validCodecFormats[c.Format] {
		return NewValidationError("format", "格式不合法，支持 json/xml/yaml/msgpack/proto")
	}
	if c.Version == "" {
		return NewValidationError("version", "版本不能为空")
	}
	if c.Status == "" {
		c.Status = CodecStatusActive
	}
	if c.Status != CodecStatusActive && c.Status != CodecStatusDeprecated {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

type CodecFilter struct {
	Format  string
	Status  string
	Keyword string
}

func (f CodecFilter) Match(c *Codec) bool {
	if f.Format != "" && c.Format != f.Format {
		return false
	}
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(c.Name), k) &&
			!strings.Contains(strings.ToLower(c.Description), k) {
			return false
		}
	}
	return true
}
