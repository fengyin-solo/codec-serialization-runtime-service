package handler

import (
	"net/http"

	"codecs/internal/model"
	"codecs/pkg/httpx"
)

func (s *Server) registerDecodeRecordRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/decode-records", s.createDecodeRecord)
	mux.HandleFunc("GET /api/decode-records", s.listDecodeRecords)
	mux.HandleFunc("GET /api/decode-records/{id}", s.getDecodeRecord)
	mux.HandleFunc("PUT /api/decode-records/{id}", s.updateDecodeRecord)
	mux.HandleFunc("DELETE /api/decode-records/{id}", s.deleteDecodeRecord)
	mux.HandleFunc("POST /api/decode-records/batch-delete", s.batchDeleteDecodeRecords)
}

type createDecodeRecordRequest struct {
	CodecID    string `json:"codec_id"`
	TypeID     string `json:"type_id"`
	InputSize  int    `json:"input_size"`
	OutputSize int    `json:"output_size"`
	DurationMs int64  `json:"duration_ms"`
	Status     string `json:"status"`
	ErrorMsg   string `json:"error_msg"`
}

func (s *Server) createDecodeRecord(w http.ResponseWriter, r *http.Request) {
	var req createDecodeRecordRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	d, err := s.svc.CreateDecodeRecord(model.DecodeRecord{CodecID: req.CodecID, TypeID: req.TypeID, InputSize: req.InputSize, OutputSize: req.OutputSize, DurationMs: req.DurationMs, Status: req.Status, ErrorMsg: req.ErrorMsg})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, d)
}

func (s *Server) listDecodeRecords(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.DecodeRecordFilter{
		CodecID: r.URL.Query().Get("codec_id"),
		Status:  r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListDecodeRecords(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getDecodeRecord(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	d, err := s.svc.GetDecodeRecord(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, d)
}

type updateDecodeRecordRequest struct {
	CodecID    string `json:"codec_id"`
	TypeID     string `json:"type_id"`
	InputSize  int    `json:"input_size"`
	OutputSize int    `json:"output_size"`
	DurationMs int64  `json:"duration_ms"`
	Status     string `json:"status"`
	ErrorMsg   string `json:"error_msg"`
}

func (s *Server) updateDecodeRecord(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateDecodeRecordRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	d, err := s.svc.UpdateDecodeRecord(id, model.DecodeRecord{CodecID: req.CodecID, TypeID: req.TypeID, InputSize: req.InputSize, OutputSize: req.OutputSize, DurationMs: req.DurationMs, Status: req.Status, ErrorMsg: req.ErrorMsg})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, d)
}

func (s *Server) deleteDecodeRecord(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteDecodeRecord(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) batchDeleteDecodeRecords(w http.ResponseWriter, r *http.Request) {
	var req batchDeleteRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	count, err := s.svc.BatchDeleteDecodeRecords(req.IDs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]interface{}{"deleted": count})
}
