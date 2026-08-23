package httpapi

import (
	"net/http"
)

// createContract POST /api/contracts
func (s *Server) createContract(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProtocolID int64  `json:"protocol_id"`
		Name       string `json:"name"`
		ProofID    int64  `json:"proof_id"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	c, err := s.svc.CreateContract(req.ProtocolID, req.Name, req.ProofID)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

// listContracts GET /api/contracts?protocol_id=N
func (s *Server) listContracts(w http.ResponseWriter, r *http.Request) {
	protocolID := queryInt(r, "protocol_id", 0)
	list, err := s.svc.ListContracts(protocolID)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// getContract GET /api/contracts/{id}
func (s *Server) getContract(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	c, err := s.svc.GetContract(id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// listContractEntries GET /api/contracts/{id}/entries
func (s *Server) listContractEntries(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	entries, err := s.svc.ListContractEntries(id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, entries)
}

// freezeContract POST /api/contracts/{id}/freeze
func (s *Server) freezeContract(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	c, err := s.svc.FreezeContract(id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// supersedeContract POST /api/contracts/{id}/supersede
func (s *Server) supersedeContract(w http.ResponseWriter, r *http.Request) {
	id, ok := requireID(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		Name      string `json:"name"`
		NewProofID int64 `json:"new_proof_id"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	c, err := s.svc.SupersedeContract(id, req.Name, req.NewProofID)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}
