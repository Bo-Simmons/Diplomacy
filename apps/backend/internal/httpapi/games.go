package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"diplomacy/apps/backend/internal/game"
	"diplomacy/apps/backend/internal/judge"
	"github.com/jackc/pgx/v5"
)

func (s *Server) localAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if r.Header.Get("X-Local-Admin") != "1" || r.Header.Get("Authorization") != "" || (origin != "" && origin != s.frontendOrigin) {
			http.Error(w, "local operator context required", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		next(w, r)
	}
}

func (s *Server) gameError(w http.ResponseWriter, err error) {
	if errors.Is(err, game.ErrInvalidOrders) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if errors.Is(err, game.ErrPhaseConflict) {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "game resource unavailable", http.StatusNotFound)
		return
	}
	s.logger.Error("game request failed", "error", err)
	http.Error(w, "game request failed", http.StatusInternalServerError)
}

func (s *Server) createGame(w http.ResponseWriter, r *http.Request) {
	id, err := s.games.Create(r.Context())
	if err != nil {
		s.gameError(w, err)
		return
	}
	w.Header().Set("Location", "/admin/games/"+strconv.FormatInt(id, 10))
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (s *Server) listGames(w http.ResponseWriter, r *http.Request) {
	games, err := s.games.List(r.Context())
	if err != nil {
		s.gameError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, games)
}

func gameID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("game"), 10, 64)
	if err != nil || id < 1 {
		http.Error(w, "invalid game id", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

func (s *Server) adminGame(w http.ResponseWriter, r *http.Request) {
	id, ok := gameID(w, r)
	if !ok {
		return
	}
	view, err := s.games.Admin(r.Context(), id)
	if err != nil {
		s.gameError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) seatGame(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || token == "" {
		http.Error(w, "seat access required", http.StatusUnauthorized)
		return
	}
	id, ok := gameID(w, r)
	if !ok {
		return
	}
	view, err := s.games.ForSeat(r.Context(), id, token)
	if err != nil {
		s.gameError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) saveOrders(w http.ResponseWriter, r *http.Request) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || token == "" {
		http.Error(w, "seat access required", http.StatusUnauthorized)
		return
	}
	id, number, ok := phaseIDs(w, r)
	if !ok {
		return
	}
	mode := r.PathValue("mode")
	if mode != "draft" && mode != "submit" {
		http.NotFound(w, r)
		return
	}
	var lines []judge.Order
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&lines); err != nil || dec.Decode(new(any)) != io.EOF {
		http.Error(w, "invalid order list", http.StatusBadRequest)
		return
	}
	if err := s.games.SaveOrders(r.Context(), id, number, token, lines, mode == "submit"); err != nil {
		s.gameError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
