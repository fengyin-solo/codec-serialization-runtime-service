package handler

import (
	"net/http"

	"codecs/internal/model"
	"codecs/pkg/httpx"
)

func (s *Server) registerCodecRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/codecs", s.createCodec)
	mux.HandleFunc("GET /api/codecs", s.listCodecs)
	mux.HandleFunc("GET /api/codecs/{id}", s.getCodec)
	mux.HandleFunc("PUT /api/codecs/{id}", s.updateCodec)
	mux.HandleFunc("DELETE /api/codecs/{id}", s.deleteCodec)
}

type createCodecRequest struct {
	Name        string `json:"name"`
	Format      string `json:"format"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func (s *Server) createCodec(w http.ResponseWriter, r *http.Request) {
	var req createCodecRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateCodec(model.Codec{Name: req.Name, Format: req.Format, Version: req.Version, Description: req.Description, Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listCodecs(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CodecFilter{
		Format:  r.URL.Query().Get("format"),
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListCodecs(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCodec(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.GetCodec(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

type updateCodecRequest struct {
	Name        string `json:"name"`
	Format      string `json:"format"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func (s *Server) updateCodec(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateCodecRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.UpdateCodec(id, model.Codec{Name: req.Name, Format: req.Format, Version: req.Version, Description: req.Description, Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteCodec(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteCodec(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
