package httpapi

import (
	"net/http"
)

// diffVersions GET /api/diff?from=N&to=M
func (s *Server) diffVersions(w http.ResponseWriter, r *http.Request) {
	from := queryInt(r, "from", 0)
	to := queryInt(r, "to", 0)
	if from <= 0 || to <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "from/to 必须为正整数"})
		return
	}
	entries, err := s.svc.DiffVersions(from, to)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, entries)
}

// stats GET /api/stats
func (s *Server) stats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.svc.Stats())
}

// health GET /api/health
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
