package handler

import (
	"net/http"

	"codecs/pkg/httpx"
)

func (s *Server) registerRecordRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/records/encode", s.recordEncode)
	mux.HandleFunc("POST /api/records/decode", s.recordDecode)
}

type encodeRequest struct {
	CodecID string                 `json:"codec_id"`
	TypeID  string                 `json:"type_id"`
	Payload map[string]interface{} `json:"payload"`
}

func (s *Server) recordEncode(w http.ResponseWriter, r *http.Request) {
	var req encodeRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	rec, data, err := s.svc.ExecuteEncode(req.CodecID, req.TypeID, req.Payload)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]interface{}{"record": rec, "data": string(data)})
}

type decodeRequest struct {
	CodecID string `json:"codec_id"`
	TypeID  string `json:"type_id"`
	Data    string `json:"data"`
}

func (s *Server) recordDecode(w http.ResponseWriter, r *http.Request) {
	var req decodeRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	rec, result, err := s.svc.ExecuteDecode(req.CodecID, req.TypeID, []byte(req.Data))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]interface{}{"record": rec, "result": result})
}
