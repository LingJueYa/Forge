package server

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/LingJueYa/forge/internal/engine"
)

// ————————————————————————————————————————
// Server
// ————————————————————————————————————————

// Server 只做一件事：HTTP 请求解析 → 调引擎 → 写响应。
type Server struct {
	engine *engine.Engine
	log    *slog.Logger
}

// New 创建 HTTP 服务并注册路由。
func New(eng *engine.Engine, log *slog.Logger) *Server {
	return &Server{
		engine: eng,
		log:    log,
	}
}

// ————————————————————————————————————————
// 路由
// ————————————————————————————————————————

// Handler 返回注册好路由的 HTTP handler。
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /specs", s.handleCreateSpec)
	mux.HandleFunc("GET /specs/{id}", s.handleGetSpec)
	mux.HandleFunc("POST /tasks", s.handleCreateTask)
	mux.HandleFunc("POST /tasks/{id}/submit", s.handleSubmit)
	mux.HandleFunc("GET /tasks/{id}", s.handleGetTask)

	return mux
}

// ————————————————————————————————————————
// 响应工具
// ————————————————————————————————————————

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Default().Error("write json response", "error", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
