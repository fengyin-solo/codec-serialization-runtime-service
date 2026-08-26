package handler

import (
	"net/http"

	"codecs/internal/model"
	"codecs/pkg/httpx"
)

func (s *Server) registerEncodeRecordRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/encode-records", s.createEncodeRecord)
	mux.HandleFunc("GET /api/encode-records", s.listEncodeRecords)
	mux.HandleFunc("GET /api/encode-records/{id}", s.getEncodeRecord)
	mux.HandleFunc("PUT /api/encode-records/{id}", s.updateEncodeRecord)
	mux.HandleFunc("DELETE /api/encode-records/{id}", s.deleteEncodeRecord)
	mux.HandleFunc("POST /api/encode-records/batch-delete", s.batchDeleteEncodeRecords)
}

type createEncodeRecordRequest struct {
	CodecID    string `json:"codec_id"`
	TypeID     string `json:"type_id"`
	InputSize  int    `json:"input_size"`
	OutputSize int    `json:"output_size"`
	DurationMs int64  `json:"duration_ms"`
	Status     string `json:"status"`
	ErrorMsg   string `json:"error_msg"`
}

func (s *Server) createEncodeRecord(w http.ResponseWriter, r *http.Request) {
	var req createEncodeRecordRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateEncodeRecord(model.EncodeRecord{CodecID: req.CodecID, TypeID: req.TypeID, InputSize: req.InputSize, OutputSize: req.OutputSize, DurationMs: req.DurationMs, Status: req.Status, ErrorMsg: req.ErrorMsg})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listEncodeRecords(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.EncodeRecordFilter{
		CodecID: r.URL.Query().Get("codec_id"),
		Status:  r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListEncodeRecords(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getEncodeRecord(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	e, err := s.svc.GetEncodeRecord(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type updateEncodeRecordRequest struct {
	CodecID    string `json:"codec_id"`
	TypeID     string `json:"type_id"`
	InputSize  int    `json:"input_size"`
	OutputSize int    `json:"output_size"`
	DurationMs int64  `json:"duration_ms"`
	Status     string `json:"status"`
	ErrorMsg   string `json:"error_msg"`
}

func (s *Server) updateEncodeRecord(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateEncodeRecordRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.UpdateEncodeRecord(id, model.EncodeRecord{CodecID: req.CodecID, TypeID: req.TypeID, InputSize: req.InputSize, OutputSize: req.OutputSize, DurationMs: req.DurationMs, Status: req.Status, ErrorMsg: req.ErrorMsg})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteEncodeRecord(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteEncodeRecord(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type batchDeleteRequest struct {
	IDs []string `json:"ids"`
}

func (s *Server) batchDeleteEncodeRecords(w http.ResponseWriter, r *http.Request) {
	var req batchDeleteRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	count, err := s.svc.BatchDeleteEncodeRecords(req.IDs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]interface{}{"deleted": count})
}
