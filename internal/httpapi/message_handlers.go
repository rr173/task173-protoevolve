package httpapi

import (
	"net/http"
)

// createMessage POST /api/versions/{id}/messages
func (s *Server) createMessage(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	m, err := s.svc.CreateMessage(id, req.Name, req.Description)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

// listMessages GET /api/versions/{id}/messages
func (s *Server) listMessages(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	list, err := s.svc.ListMessages(id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// getMessage GET /api/messages/{id}
func (s *Server) getMessage(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	m, err := s.svc.GetMessage(id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}

// addField POST /api/messages/{id}/fields
func (s *Server) addField(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		Number       int    `json:"number"`
		Name         string `json:"name"`
		Type         string `json:"type"`
		Semantics    string `json:"semantics"`
		HasDefault   bool   `json:"has_default"`
		DefaultValue string `json:"default_value"`
		Owner        string `json:"owner"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	f, err := s.svc.AddField(id, req.Number, req.Name, req.Type, req.Semantics,
		req.HasDefault, req.DefaultValue, req.Owner)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, f)
}

// listFields GET /api/messages/{id}/fields
func (s *Server) listFields(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	list, err := s.svc.ListMessageFields(id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// changeFieldSemantics PATCH /api/fields/{id}
func (s *Server) changeFieldSemantics(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		Semantics    string `json:"semantics"`
		HasDefault   bool   `json:"has_default"`
		DefaultValue string `json:"default_value"`
		Owner        string `json:"owner"`
		ChangeCount  int    `json:"expected_change_count"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	f, err := s.svc.ChangeFieldSemantics(id, req.Semantics, req.HasDefault,
		req.DefaultValue, req.Owner, req.ChangeCount)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

// deprecateField POST /api/fields/{id}/deprecate
func (s *Server) deprecateField(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		Owner string `json:"owner"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	f, err := s.svc.DeprecateField(id, req.Owner)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}
