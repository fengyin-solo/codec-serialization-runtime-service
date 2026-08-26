package service

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"sort"
	"time"

	"codecs/internal/model"
	"codecs/internal/store"
	"codecs/pkg/idgen"
)

type XMLEntry struct {
	XMLName xml.Name `xml:"entry"`
	Key     string   `xml:"key,attr"`
	Value   string   `xml:",chardata"`
}

type XMLDoc struct {
	XMLName xml.Name   `xml:"doc"`
	Entries []XMLEntry `xml:"entry"`
}

func mapToXMLDoc(m map[string]interface{}) *XMLDoc {
	doc := &XMLDoc{Entries: make([]XMLEntry, 0, len(m))}
	for k, v := range m {
		doc.Entries = append(doc.Entries, XMLEntry{Key: k, Value: toString(v)})
	}
	return doc
}

func xmlDocToMap(doc *XMLDoc) map[string]interface{} {
	m := make(map[string]interface{}, len(doc.Entries))
	for _, e := range doc.Entries {
		m[e.Key] = e.Value
	}
	return m
}

func toString(v interface{}) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func (s *Service) encodeData(format string, payload map[string]interface{}) ([]byte, error) {
	switch format {
	case model.CodecFormatJSON:
		return json.Marshal(payload)
	case model.CodecFormatXML:
		return xml.Marshal(mapToXMLDoc(payload))
	default:
		return nil, model.NewValidationError("format", "不支持的编码格式，仅支持 json/xml")
	}
}

func (s *Service) decodeData(format string, data []byte) (map[string]interface{}, error) {
	switch format {
	case model.CodecFormatJSON:
		var m map[string]interface{}
		if err := json.Unmarshal(data, &m); err != nil {
			return nil, model.NewValidationError("data", "JSON 解码失败: "+err.Error())
		}
		return m, nil
	case model.CodecFormatXML:
		var doc XMLDoc
		if err := xml.Unmarshal(data, &doc); err != nil {
			return nil, model.NewValidationError("data", "XML 解码失败: "+err.Error())
		}
		return xmlDocToMap(&doc), nil
	default:
		return nil, model.NewValidationError("format", "不支持的解码格式，仅支持 json/xml")
	}
}

func (s *Service) ExecuteEncode(codecID, typeID string, payload map[string]interface{}) (*model.EncodeRecord, []byte, error) {
	codec, err := s.store.GetCodec(codecID)
	if err != nil {
		if err == store.ErrNotFound {
			return nil, nil, model.NewValidationError("codec_id", "Codec 不存在")
		}
		return nil, nil, err
	}
	if _, err := s.store.GetTypeRegistry(typeID); err != nil {
		if err == store.ErrNotFound {
			return nil, nil, model.NewValidationError("type_id", "TypeRegistry 不存在")
		}
		return nil, nil, err
	}
	start := time.Now()
	data, err := s.encodeData(codec.Format, payload)
	duration := time.Since(start).Milliseconds()
	inputBytes, _ := json.Marshal(payload)
	rec := &model.EncodeRecord{
		ID:         idgen.Hex(),
		CodecID:    codecID,
		TypeID:     typeID,
		InputSize:  len(inputBytes),
		OutputSize: len(data),
		DurationMs: duration,
		EncodedAt:  time.Now(),
	}
	if err != nil {
		rec.Status = model.RecordStatusFailed
		rec.ErrorMsg = err.Error()
	} else {
		rec.Status = model.RecordStatusSuccess
	}
	_ = s.store.CreateEncodeRecord(rec)
	if err != nil {
		return rec, nil, err
	}
	return rec, data, nil
}

func (s *Service) ExecuteDecode(codecID, typeID string, data []byte) (*model.DecodeRecord, map[string]interface{}, error) {
	codec, err := s.store.GetCodec(codecID)
	if err != nil {
		if err == store.ErrNotFound {
			return nil, nil, model.NewValidationError("codec_id", "Codec 不存在")
		}
		return nil, nil, err
	}
	if _, err := s.store.GetTypeRegistry(typeID); err != nil {
		if err == store.ErrNotFound {
			return nil, nil, model.NewValidationError("type_id", "TypeRegistry 不存在")
		}
		return nil, nil, err
	}
	start := time.Now()
	result, err := s.decodeData(codec.Format, data)
	duration := time.Since(start).Milliseconds()
	rec := &model.DecodeRecord{
		ID:         idgen.Hex(),
		CodecID:    codecID,
		TypeID:     typeID,
		InputSize:  len(data),
		OutputSize: 0,
		DurationMs: duration,
		DecodedAt:  time.Now(),
	}
	if err != nil {
		rec.Status = model.RecordStatusFailed
		rec.ErrorMsg = err.Error()
	} else {
		rec.Status = model.RecordStatusSuccess
		out, _ := json.Marshal(result)
		rec.OutputSize = len(out)
	}
	_ = s.store.CreateDecodeRecord(rec)
	if err != nil {
		return rec, nil, err
	}
	return rec, result, nil
}

func (s *Service) CreateEncodeRecord(input model.EncodeRecord) (*model.EncodeRecord, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCodec(input.CodecID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("codec_id", "Codec 不存在")
		}
		return nil, err
	}
	if _, err := s.store.GetTypeRegistry(input.TypeID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("type_id", "TypeRegistry 不存在")
		}
		return nil, err
	}
	e := &model.EncodeRecord{
		ID:         idgen.Hex(),
		CodecID:    input.CodecID,
		TypeID:     input.TypeID,
		InputSize:  input.InputSize,
		OutputSize: input.OutputSize,
		DurationMs: input.DurationMs,
		Status:     input.Status,
		ErrorMsg:   input.ErrorMsg,
		EncodedAt:  time.Now(),
	}
	if e.Status == "" {
		e.Status = model.RecordStatusSuccess
	}
	if err := s.store.CreateEncodeRecord(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) GetEncodeRecord(id string) (*model.EncodeRecord, error) {
	return s.store.GetEncodeRecord(id)
}

func (s *Service) ListEncodeRecords(filter model.EncodeRecordFilter, page, size int) ([]*model.EncodeRecord, int, error) {
	all := s.store.ListEncodeRecords()
	matched := make([]*model.EncodeRecord, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].EncodedAt.After(matched[j].EncodedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.EncodeRecord{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateEncodeRecord(id string, input model.EncodeRecord) (*model.EncodeRecord, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	e, err := s.store.GetEncodeRecord(id)
	if err != nil {
		return nil, err
	}
	e.CodecID = input.CodecID
	e.TypeID = input.TypeID
	e.InputSize = input.InputSize
	e.OutputSize = input.OutputSize
	e.DurationMs = input.DurationMs
	e.Status = input.Status
	e.ErrorMsg = input.ErrorMsg
	if err := s.store.UpdateEncodeRecord(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) DeleteEncodeRecord(id string) error {
	return s.store.DeleteEncodeRecord(id)
}

func (s *Service) BatchDeleteEncodeRecords(ids []string) (int, error) {
	return s.store.BatchDeleteEncodeRecords(ids)
}

func (s *Service) CreateDecodeRecord(input model.DecodeRecord) (*model.DecodeRecord, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCodec(input.CodecID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("codec_id", "Codec 不存在")
		}
		return nil, err
	}
	if _, err := s.store.GetTypeRegistry(input.TypeID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("type_id", "TypeRegistry 不存在")
		}
		return nil, err
	}
	d := &model.DecodeRecord{
		ID:         idgen.Hex(),
		CodecID:    input.CodecID,
		TypeID:     input.TypeID,
		InputSize:  input.InputSize,
		OutputSize: input.OutputSize,
		DurationMs: input.DurationMs,
		Status:     input.Status,
		ErrorMsg:   input.ErrorMsg,
		DecodedAt:  time.Now(),
	}
	if d.Status == "" {
		d.Status = model.RecordStatusSuccess
	}
	if err := s.store.CreateDecodeRecord(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *Service) GetDecodeRecord(id string) (*model.DecodeRecord, error) {
	return s.store.GetDecodeRecord(id)
}

func (s *Service) ListDecodeRecords(filter model.DecodeRecordFilter, page, size int) ([]*model.DecodeRecord, int, error) {
	all := s.store.ListDecodeRecords()
	matched := make([]*model.DecodeRecord, 0, len(all))
	for _, d := range all {
		if filter.Match(d) {
			matched = append(matched, d)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].DecodedAt.After(matched[j].DecodedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.DecodeRecord{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateDecodeRecord(id string, input model.DecodeRecord) (*model.DecodeRecord, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	d, err := s.store.GetDecodeRecord(id)
	if err != nil {
		return nil, err
	}
	d.CodecID = input.CodecID
	d.TypeID = input.TypeID
	d.InputSize = input.InputSize
	d.OutputSize = input.OutputSize
	d.DurationMs = input.DurationMs
	d.Status = input.Status
	d.ErrorMsg = input.ErrorMsg
	if err := s.store.UpdateDecodeRecord(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *Service) DeleteDecodeRecord(id string) error {
	return s.store.DeleteDecodeRecord(id)
}

func (s *Service) BatchDeleteDecodeRecords(ids []string) (int, error) {
	return s.store.BatchDeleteDecodeRecords(ids)
}

func (s *Service) CompareCodecRecords(codecID string) (int, int, error) {
	encAll := s.store.ListEncodeRecords()
	decAll := s.store.ListDecodeRecords()
	var encCount, decCount int
	for _, e := range encAll {
		if e.CodecID == codecID {
			encCount++
		}
	}
	for _, d := range decAll {
		if d.CodecID == codecID {
			decCount++
		}
	}
	return encCount, decCount, nil
}

func xmlMarshalCompact(v interface{}) ([]byte, error) {
	b, err := xml.Marshal(v)
	if err != nil {
		return nil, err
	}
	return bytes.ReplaceAll(b, []byte("\n"), []byte{}), nil
}
