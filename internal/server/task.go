package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/LingJueYa/forge/internal/engine"
	"github.com/LingJueYa/forge/internal/task"
)

// ————————————————————————————————————————
// 任务 handler
// ————————————————————————————————————————

func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID            string `json:"id"`
		SpecID        string `json:"spec_id"`
		PaymentMethod string `json:"payment_method"`
		Amount        int64  `json:"amount"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	t, err := s.engine.CreateTask(r.Context(), req.ID, req.SpecID, req.PaymentMethod, req.Amount)
	if err != nil {
		switch {
		case errors.Is(err, engine.ErrNotFound):
			writeError(w, http.StatusBadRequest, "spec not found")
		case errors.Is(err, engine.ErrPayment):
			writeError(w, http.StatusPaymentRequired, "payment authorization failed")
		default:
			writeError(w, http.StatusInternalServerError, "create task failed")
		}
		s.log.Error("create task", "error", err)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{
		"id":     t.ID,
		"status": string(task.Authorized),
	})
}

func (s *Server) handleSubmit(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req struct {
		Workspace string `json:"workspace"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	if err := s.engine.Submit(r.Context(), id, req.Workspace); err != nil {
		writeError(w, http.StatusInternalServerError, "processing failed")
		s.log.Error("process submission", "task_id", id, "error", err)
		return
	}

	t, err := s.engine.GetTask(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "get task failed")
		return
	}

	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handleGetTask(w http.ResponseWriter, r *http.Request) {
	t, err := s.engine.GetTask(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}

	writeJSON(w, http.StatusOK, t)
}
