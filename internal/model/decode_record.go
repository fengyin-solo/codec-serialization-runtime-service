package model

import (
	"strings"
	"time"
)

type DecodeRecord struct {
	ID         string    `json:"id"`
	CodecID    string    `json:"codec_id"`
	TypeID     string    `json:"type_id"`
	InputSize  int       `json:"input_size"`
	OutputSize int       `json:"output_size"`
	DurationMs int64     `json:"duration_ms"`
	Status     string    `json:"status"`
	ErrorMsg   string    `json:"error_msg,omitempty"`
	DecodedAt  time.Time `json:"decoded_at"`
}

func (d *DecodeRecord) Validate() error {
	d.CodecID = strings.TrimSpace(d.CodecID)
	d.TypeID = strings.TrimSpace(d.TypeID)
	if d.CodecID == "" {
		return NewValidationError("codec_id", "CodecID 不能为空")
	}
	if d.TypeID == "" {
		return NewValidationError("type_id", "TypeID 不能为空")
	}
	if d.Status == "" {
		d.Status = RecordStatusSuccess
	}
	if d.Status != RecordStatusSuccess && d.Status != RecordStatusFailed {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

type DecodeRecordFilter struct {
	CodecID string
	Status  string
}

func (f DecodeRecordFilter) Match(d *DecodeRecord) bool {
	if f.CodecID != "" && d.CodecID != f.CodecID {
		return false
	}
	if f.Status != "" && d.Status != f.Status {
		return false
	}
	return true
}
