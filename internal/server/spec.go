package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/LingJueYa/forge/internal/engine"
	"github.com/LingJueYa/forge/internal/forge"
)

// ————————————————————————————————————————
// 规范 handler
// ————————————————————————————————————————

func (s *Server) handleCreateSpec(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID         string         `json:"id"`
		Spec       forge.EvalSpec `json:"spec"`
		ProviderID string         `json:"provider_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	hash, err := s.engine.RegisterSpec(r.Context(), req.ID, req.Spec, req.ProviderID)
	if err != nil {
		if errors.Is(err, engine.ErrValidation) {
			writeError(w, http.StatusBadRequest, err.Error())
		} else {
			writeError(w, http.StatusInternalServerError, "create spec failed")
		}
		s.log.Error("register spec", "error", err)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{
		"id":   req.ID,
		"hash": fmt.Sprintf("%x", hash),
	})
}

func (s *Server) handleGetSpec(w http.ResponseWriter, r *http.Request) {
	spec, err := s.engine.GetSpec(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "spec not found")
		return
	}

	writeJSON(w, http.StatusOK, spec)
}
