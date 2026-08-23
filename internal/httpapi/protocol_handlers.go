package httpapi

import (
	"net/http"
)

// createProtocol POST /api/protocols
func (s *Server) createProtocol(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Owner       string `json:"owner"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	p, err := s.svc.CreateProtocol(req.Name, req.Description, req.Owner)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

// listProtocols GET /api/protocols
func (s *Server) listProtocols(w http.ResponseWriter, r *http.Request) {
	list, err := s.svc.ListProtocols()
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// getProtocol GET /api/protocols/{id}
func (s *Server) getProtocol(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	p, err := s.svc.GetProtocol(id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// createVersion POST /api/protocols/{id}/versions
func (s *Server) createVersion(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		Major int `json:"major"`
		Minor int `json:"minor"`
		Patch int `json:"patch"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	v, err := s.svc.CreateVersion(id, req.Major, req.Minor, req.Patch)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

// listVersions GET /api/protocols/{id}/versions
func (s *Server) listVersions(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	list, err := s.svc.ListVersions(id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// getVersion GET /api/versions/{id}
func (s *Server) getVersion(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	v, err := s.svc.GetVersion(id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// validateVersion POST /api/versions/{id}/validate
func (s *Server) validateVersion(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	v, err := s.svc.ValidateVersion(id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// publishVersion POST /api/versions/{id}/publish
func (s *Server) publishVersion(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	v, err := s.svc.PublishVersion(id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// retireVersion POST /api/versions/{id}/retire
func (s *Server) retireVersion(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	v, err := s.svc.RetireVersion(id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}
