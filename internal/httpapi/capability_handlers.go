package httpapi

import (
	"net/http"
)

// declareCapability POST /api/versions/{id}/capabilities
func (s *Server) declareCapability(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		Name         string `json:"name"`
		Description  string `json:"description"`
		ExclusiveKey string `json:"exclusive_key"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	c, err := s.svc.DeclareCapability(id, req.Name, req.Description, req.ExclusiveKey)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

// listCapabilities GET /api/versions/{id}/capabilities
func (s *Server) listCapabilities(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	list, err := s.svc.ListCapabilities(id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// createEndpoint POST /api/protocols/{id}/endpoints
func (s *Server) createEndpoint(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		Name          string   `json:"name"`
		Role          string   `json:"role"`
		MinMajor      int      `json:"min_major"`
		MinMinor      int      `json:"min_minor"`
		MaxMajor      int      `json:"max_major"`
		MaxMinor      int      `json:"max_minor"`
		RejectUnknown bool     `json:"reject_unknown"`
		Capabilities  []string `json:"capabilities"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	e, err := s.svc.CreateEndpoint(id, req.Name, req.Role,
		req.MinMajor, req.MinMinor, req.MaxMajor, req.MaxMinor,
		req.RejectUnknown, req.Capabilities)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, e)
}

// listEndpoints GET /api/protocols/{id}/endpoints
func (s *Server) listEndpoints(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	list, err := s.svc.ListEndpoints(id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// getEndpoint GET /api/endpoints/{id}
func (s *Server) getEndpoint(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	e, err := s.svc.GetEndpoint(id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, e)
}
