package model

import (
	"strings"
	"time"
)

const (
	RecordStatusSuccess = "success"
	RecordStatusFailed  = "failed"
)

type EncodeRecord struct {
	ID         string    `json:"id"`
	CodecID    string    `json:"codec_id"`
	TypeID     string    `json:"type_id"`
	InputSize  int       `json:"input_size"`
	OutputSize int       `json:"output_size"`
	DurationMs int64     `json:"duration_ms"`
	Status     string    `json:"status"`
	ErrorMsg   string    `json:"error_msg,omitempty"`
	EncodedAt  time.Time `json:"encoded_at"`
}

func (e *EncodeRecord) Validate() error {
	e.CodecID = strings.TrimSpace(e.CodecID)
	e.TypeID = strings.TrimSpace(e.TypeID)
	if e.CodecID == "" {
		return NewValidationError("codec_id", "CodecID 不能为空")
	}
	if e.TypeID == "" {
		return NewValidationError("type_id", "TypeID 不能为空")
	}
	if e.Status == "" {
		e.Status = RecordStatusSuccess
	}
	if e.Status != RecordStatusSuccess && e.Status != RecordStatusFailed {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

type EncodeRecordFilter struct {
	CodecID string
	Status  string
}

func (f EncodeRecordFilter) Match(e *EncodeRecord) bool {
	if f.CodecID != "" && e.CodecID != f.CodecID {
		return false
	}
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	return true
}
