package handler

import (
	"net/http"

	"codecs/internal/model"
	"codecs/pkg/httpx"
)

func (s *Server) registerSchemaVersionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/schema-versions", s.createSchemaVersion)
	mux.HandleFunc("GET /api/schema-versions", s.listSchemaVersions)
	mux.HandleFunc("GET /api/schema-versions/{id}", s.getSchemaVersion)
	mux.HandleFunc("PUT /api/schema-versions/{id}", s.updateSchemaVersion)
	mux.HandleFunc("DELETE /api/schema-versions/{id}", s.deleteSchemaVersion)
}

type createSchemaVersionRequest struct {
	TypeID     string `json:"type_id"`
	Version    string `json:"version"`
	SchemaJSON string `json:"schema_json"`
	ChangeLog  string `json:"change_log"`
}

func (s *Server) createSchemaVersion(w http.ResponseWriter, r *http.Request) {
	var req createSchemaVersionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	v, err := s.svc.CreateSchemaVersion(model.SchemaVersion{TypeID: req.TypeID, Version: req.Version, SchemaJSON: req.SchemaJSON, ChangeLog: req.ChangeLog})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, v)
}

func (s *Server) listSchemaVersions(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.SchemaVersionFilter{
		TypeID: r.URL.Query().Get("type_id"),
	}
	items, total, err := s.svc.ListSchemaVersions(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getSchemaVersion(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	v, err := s.svc.GetSchemaVersion(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, v)
}

type updateSchemaVersionRequest struct {
	TypeID     string `json:"type_id"`
	Version    string `json:"version"`
	SchemaJSON string `json:"schema_json"`
	ChangeLog  string `json:"change_log"`
}

func (s *Server) updateSchemaVersion(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateSchemaVersionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	v, err := s.svc.UpdateSchemaVersion(id, model.SchemaVersion{TypeID: req.TypeID, Version: req.Version, SchemaJSON: req.SchemaJSON, ChangeLog: req.ChangeLog})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, v)
}

func (s *Server) deleteSchemaVersion(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteSchemaVersion(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
