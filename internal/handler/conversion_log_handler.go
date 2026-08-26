package handler

import (
	"net/http"

	"codecs/internal/model"
	"codecs/pkg/httpx"
)

func (s *Server) registerConversionLogRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/conversion-logs", s.createConversionLog)
	mux.HandleFunc("GET /api/conversion-logs", s.listConversionLogs)
	mux.HandleFunc("GET /api/conversion-logs/{id}", s.getConversionLog)
	mux.HandleFunc("PUT /api/conversion-logs/{id}", s.updateConversionLog)
	mux.HandleFunc("DELETE /api/conversion-logs/{id}", s.deleteConversionLog)
}

type createConversionLogRequest struct {
	FromCodecID string `json:"from_codec_id"`
	ToCodecID   string `json:"to_codec_id"`
	TypeID      string `json:"type_id"`
	Status      string `json:"status"`
	DurationMs  int64  `json:"duration_ms"`
	ErrorMsg    string `json:"error_msg"`
}

func (s *Server) createConversionLog(w http.ResponseWriter, r *http.Request) {
	var req createConversionLogRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateConversionLog(model.ConversionLog{FromCodecID: req.FromCodecID, ToCodecID: req.ToCodecID, TypeID: req.TypeID, Status: req.Status, DurationMs: req.DurationMs, ErrorMsg: req.ErrorMsg})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listConversionLogs(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ConversionLogFilter{
		FromCodecID: r.URL.Query().Get("from_codec_id"),
		ToCodecID:   r.URL.Query().Get("to_codec_id"),
		Status:      r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListConversionLogs(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getConversionLog(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.GetConversionLog(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

type updateConversionLogRequest struct {
	FromCodecID string `json:"from_codec_id"`
	ToCodecID   string `json:"to_codec_id"`
	TypeID      string `json:"type_id"`
	Status      string `json:"status"`
	DurationMs  int64  `json:"duration_ms"`
	ErrorMsg    string `json:"error_msg"`
}

func (s *Server) updateConversionLog(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateConversionLogRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.UpdateConversionLog(id, model.ConversionLog{FromCodecID: req.FromCodecID, ToCodecID: req.ToCodecID, TypeID: req.TypeID, Status: req.Status, DurationMs: req.DurationMs, ErrorMsg: req.ErrorMsg})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteConversionLog(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteConversionLog(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
