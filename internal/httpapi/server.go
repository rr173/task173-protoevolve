// Package httpapi 提供 /api 前缀的 HTTP 接口层。
package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"task173-protoevolve/internal/model"
	"task173-protoevolve/internal/service"
)

// Server 持有 HTTP 处理器所需依赖。
type Server struct {
	svc *service.Service
	mux *http.ServeMux
}

// New 构造 HTTP Server 并注册全部路由。
func New(svc *service.Service) *Server {
	s := &Server{svc: svc, mux: http.NewServeMux()}
	s.register()
	return s
}

// Handler 返回根处理器。
func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) register() {
	// 协议。
	s.mux.HandleFunc("POST /api/protocols", s.createProtocol)
	s.mux.HandleFunc("GET /api/protocols", s.listProtocols)
	s.mux.HandleFunc("GET /api/protocols/{id}", s.getProtocol)
	s.mux.HandleFunc("POST /api/protocols/{id}/versions", s.createVersion)
	s.mux.HandleFunc("GET /api/protocols/{id}/versions", s.listVersions)
	s.mux.HandleFunc("POST /api/protocols/{id}/endpoints", s.createEndpoint)
	s.mux.HandleFunc("GET /api/protocols/{id}/endpoints", s.listEndpoints)
	// 版本。
	s.mux.HandleFunc("GET /api/versions/{id}", s.getVersion)
	s.mux.HandleFunc("POST /api/versions/{id}/validate", s.validateVersion)
	s.mux.HandleFunc("POST /api/versions/{id}/publish", s.publishVersion)
	s.mux.HandleFunc("POST /api/versions/{id}/retire", s.retireVersion)
	s.mux.HandleFunc("POST /api/versions/{id}/messages", s.createMessage)
	s.mux.HandleFunc("GET /api/versions/{id}/messages", s.listMessages)
	s.mux.HandleFunc("POST /api/versions/{id}/capabilities", s.declareCapability)
	s.mux.HandleFunc("GET /api/versions/{id}/capabilities", s.listCapabilities)
	// 消息与字段。
	s.mux.HandleFunc("GET /api/messages/{id}", s.getMessage)
	s.mux.HandleFunc("POST /api/messages/{id}/fields", s.addField)
	s.mux.HandleFunc("GET /api/messages/{id}/fields", s.listFields)
	s.mux.HandleFunc("PATCH /api/fields/{id}", s.changeFieldSemantics)
	s.mux.HandleFunc("POST /api/fields/{id}/deprecate", s.deprecateField)
	// 端点。
	s.mux.HandleFunc("GET /api/endpoints/{id}", s.getEndpoint)
	// 证明。
	s.mux.HandleFunc("POST /api/proofs", s.createProof)
	s.mux.HandleFunc("GET /api/proofs", s.listProofs)
	s.mux.HandleFunc("GET /api/proofs/{id}", s.getProof)
	s.mux.HandleFunc("GET /api/proofs/{id}/steps", s.listProofSteps)
	// 契约。
	s.mux.HandleFunc("POST /api/contracts", s.createContract)
	s.mux.HandleFunc("GET /api/contracts", s.listContracts)
	s.mux.HandleFunc("GET /api/contracts/{id}", s.getContract)
	s.mux.HandleFunc("GET /api/contracts/{id}/entries", s.listContractEntries)
	s.mux.HandleFunc("POST /api/contracts/{id}/freeze", s.freezeContract)
	s.mux.HandleFunc("POST /api/contracts/{id}/supersede", s.supersedeContract)
	// 差异与自检。
	s.mux.HandleFunc("GET /api/diff", s.diffVersions)
	s.mux.HandleFunc("GET /api/stats", s.stats)
	s.mux.HandleFunc("GET /api/health", s.health)
}

// ---------- 通用辅助 ----------

func (s *Server) writeErr(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	switch {
	case model.IsNotFound(err):
		status = http.StatusNotFound
	case model.IsConflict(err):
		status = http.StatusConflict
	case model.IsState(err):
		status = http.StatusConflict
	case model.IsInvalid(err):
		status = http.StatusBadRequest
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func parseID(r *http.Request, key string) (int64, bool) {
	v := r.PathValue(key)
	id, err := strconv.ParseInt(v, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func requireID(w http.ResponseWriter, r *http.Request, key string) (int64, bool) {
	id, ok := parseID(r, key)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "路径参数 " + key + " 非法"})
		return 0, false
	}
	return id, true
}

func decodeBody(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求体解析失败: " + err.Error()})
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func queryInt(r *http.Request, key string, def int64) int64 {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	id, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return def
	}
	return id
}

func trimPath(r *http.Request) string {
	return strings.TrimSpace(r.URL.Path)
}
