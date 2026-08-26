package model

import (
	"strings"
	"time"
)

type ConversionLog struct {
	ID           string    `json:"id"`
	FromCodecID  string    `json:"from_codec_id"`
	ToCodecID    string    `json:"to_codec_id"`
	TypeID       string    `json:"type_id"`
	Status       string    `json:"status"`
	DurationMs   int64     `json:"duration_ms"`
	ErrorMsg     string    `json:"error_msg,omitempty"`
	ConvertedAt  time.Time `json:"converted_at"`
}

func (c *ConversionLog) Validate() error {
	c.FromCodecID = strings.TrimSpace(c.FromCodecID)
	c.ToCodecID = strings.TrimSpace(c.ToCodecID)
	c.TypeID = strings.TrimSpace(c.TypeID)
	if c.FromCodecID == "" {
		return NewValidationError("from_codec_id", "来源 CodecID 不能为空")
	}
	if c.ToCodecID == "" {
		return NewValidationError("to_codec_id", "目标 CodecID 不能为空")
	}
	if c.TypeID == "" {
		return NewValidationError("type_id", "TypeID 不能为空")
	}
	if c.Status == "" {
		c.Status = RecordStatusSuccess
	}
	if c.Status != RecordStatusSuccess && c.Status != RecordStatusFailed {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

type ConversionLogFilter struct {
	FromCodecID string
	ToCodecID   string
	Status      string
}

func (f ConversionLogFilter) Match(c *ConversionLog) bool {
	if f.FromCodecID != "" && c.FromCodecID != f.FromCodecID {
		return false
	}
	if f.ToCodecID != "" && c.ToCodecID != f.ToCodecID {
		return false
	}
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	return true
}
