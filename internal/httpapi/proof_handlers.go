package httpapi

import (
	"net/http"
)

// createProof POST /api/proofs
func (s *Server) createProof(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProtocolID       int64 `json:"protocol_id"`
		ClientEndpointID int64 `json:"client_endpoint_id"`
		ServerEndpointID int64 `json:"server_endpoint_id"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	if req.ProtocolID <= 0 || req.ClientEndpointID <= 0 || req.ServerEndpointID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "protocol_id/client_endpoint_id/server_endpoint_id 必须为正整数"})
		return
	}
	p, err := s.svc.CreateProof(req.ProtocolID, req.ClientEndpointID, req.ServerEndpointID)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

// listProofs GET /api/proofs?protocol_id=N
func (s *Server) listProofs(w http.ResponseWriter, r *http.Request) {
	protocolID := queryInt(r, "protocol_id", 0)
	list, err := s.svc.ListProofs(protocolID)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// getProof GET /api/proofs/{id}
func (s *Server) getProof(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	p, err := s.svc.GetProof(id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// listProofSteps GET /api/proofs/{id}/steps
func (s *Server) listProofSteps(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	steps, err := s.svc.ListProofSteps(id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, steps)
}
