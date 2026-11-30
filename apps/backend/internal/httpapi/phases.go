package httpapi

import (
	"net/http"
	"strconv"
)

func phaseIDs(w http.ResponseWriter, r *http.Request) (int64, int, bool) {
	id, ok := gameID(w, r)
	if !ok {
		return 0, 0, false
	}
	number, err := strconv.ParseInt(r.PathValue("phase"), 10, 32)
	if err != nil || number < 1 {
		http.Error(w, "invalid phase number", http.StatusBadRequest)
		return 0, 0, false
	}
	return id, int(number), true
}

func (s *Server) advancePhase(w http.ResponseWriter, r *http.Request) {
	id, number, ok := phaseIDs(w, r)
	if !ok {
		return
	}
	if err := s.games.Advance(r.Context(), id, number, r.PathValue("action")); err != nil {
		s.gameError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) phaseSnapshot(w http.ResponseWriter, r *http.Request) {
	id, number, ok := phaseIDs(w, r)
	if !ok {
		return
	}
	position, err := s.games.Snapshot(r.Context(), id, number)
	if err != nil {
		s.gameError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, position)
}
