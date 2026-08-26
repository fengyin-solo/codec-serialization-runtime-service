package handler

import (
	"net/http"

	"codecs/internal/model"
	"codecs/pkg/httpx"
)

func (s *Server) registerTypeRegistryRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/type-registries", s.createTypeRegistry)
	mux.HandleFunc("GET /api/type-registries", s.listTypeRegistries)
	mux.HandleFunc("GET /api/type-registries/{id}", s.getTypeRegistry)
	mux.HandleFunc("PUT /api/type-registries/{id}", s.updateTypeRegistry)
	mux.HandleFunc("DELETE /api/type-registries/{id}", s.deleteTypeRegistry)
	mux.HandleFunc("POST /api/type-registries/batch", s.batchRegisterTypeRegistry)
}

type createTypeRegistryRequest struct {
	Name       string `json:"name"`
	GoType     string `json:"go_type"`
	CodecID    string `json:"codec_id"`
	SchemaJSON string `json:"schema_json"`
}

func (s *Server) createTypeRegistry(w http.ResponseWriter, r *http.Request) {
	var req createTypeRegistryRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	t, err := s.svc.CreateTypeRegistry(model.TypeRegistry{Name: req.Name, GoType: req.GoType, CodecID: req.CodecID, SchemaJSON: req.SchemaJSON})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, t)
}

func (s *Server) listTypeRegistries(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.TypeRegistryFilter{
		CodecID: r.URL.Query().Get("codec_id"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListTypeRegistries(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getTypeRegistry(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	t, err := s.svc.GetTypeRegistry(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, t)
}

type updateTypeRegistryRequest struct {
	Name       string `json:"name"`
	GoType     string `json:"go_type"`
	CodecID    string `json:"codec_id"`
	SchemaJSON string `json:"schema_json"`
}

func (s *Server) updateTypeRegistry(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateTypeRegistryRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	t, err := s.svc.UpdateTypeRegistry(id, model.TypeRegistry{Name: req.Name, GoType: req.GoType, CodecID: req.CodecID, SchemaJSON: req.SchemaJSON})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, t)
}

func (s *Server) deleteTypeRegistry(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteTypeRegistry(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type batchRegisterTypeRegistryRequest struct {
	Items []createTypeRegistryRequest `json:"items"`
}

func (s *Server) batchRegisterTypeRegistry(w http.ResponseWriter, r *http.Request) {
	var req batchRegisterTypeRegistryRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	inputs := make([]model.TypeRegistry, 0, len(req.Items))
	for _, item := range req.Items {
		inputs = append(inputs, model.TypeRegistry{Name: item.Name, GoType: item.GoType, CodecID: item.CodecID, SchemaJSON: item.SchemaJSON})
	}
	count, err := s.svc.BatchRegisterTypeRegistry(inputs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, map[string]interface{}{"created": count})
}
