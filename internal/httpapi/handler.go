package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/TheOneHP/go-webhook-dispatch-engine/internal/domain"
	"github.com/TheOneHP/go-webhook-dispatch-engine/internal/engine"
)

const maxWebhookBodyBytes = 1 << 20 // 1 MiB

// Server exposes the HTTP API for webhook dispatch and order inspection.
type Server struct {
	dispatcher    *engine.Dispatcher
	webhookSecret string
	mux           *http.ServeMux
}

// NewServer constructs a configured HTTP handler.
func NewServer(dispatcher *engine.Dispatcher, webhookSecret string) *Server {
	s := &Server{
		dispatcher:    dispatcher,
		webhookSecret: webhookSecret,
		mux:           http.NewServeMux(),
	}
	s.mux.HandleFunc("GET /health", s.handleHealth)
	s.mux.HandleFunc("POST /v1/webhooks/dispatch", s.handleWebhook)
	s.mux.HandleFunc("GET /v1/orders/{id}", s.handleGetOrder)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBodyBytes))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "failed to read body"})
		return
	}

	if !VerifySignature(s.webhookSecret, body, r.Header.Get("X-Webhook-Signature")) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid webhook signature"})
		return
	}

	var ev engine.DispatchEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json payload"})
		return
	}

	res, err := s.dispatcher.Process(ev)
	if err != nil {
		status := http.StatusBadRequest
		switch {
		case errors.Is(err, engine.ErrOrderNotFound):
			status = http.StatusNotFound
		case errors.Is(err, domain.ErrInvalidTransition):
			status = http.StatusConflict
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleGetOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	order, err := s.dispatcher.GetOrder(id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, order)
}
