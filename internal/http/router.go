package http

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"jarvis/internal/integrations"
	"jarvis/internal/models"
	"jarvis/internal/services/agile"
)

type Server struct {
	agileService *agile.Service
	dispatcher   *integrations.Dispatcher
}

func NewServer(agileService *agile.Service, dispatcher *integrations.Dispatcher) *Server {
	return &Server{agileService: agileService, dispatcher: dispatcher}
}

func (s *Server) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("POST /api/v1/messages", s.createMessage)
	mux.HandleFunc("POST /api/v1/standups/auto", s.autoStandup)
	mux.HandleFunc("POST /api/v1/retrospectives/summarize", s.summarize)
	mux.HandleFunc("POST /api/v1/polls/generate-options", s.generatePollOptions)
	mux.HandleFunc("POST /api/v1/sentiment/analyze", s.sentiment)
	mux.HandleFunc("POST /api/v1/integrations/events", s.ingestIntegrationEvent)
	return withJSONContentType(mux)
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) createMessage(w http.ResponseWriter, r *http.Request) {
	var message models.Message
	if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := s.agileService.SaveMessage(ctx, message); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusCreated, map[string]string{"status": "saved"})
}

func (s *Server) autoStandup(w http.ResponseWriter, r *http.Request) {
	var req models.StandupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	result, err := s.agileService.AutoStandup(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"standup": result})
}

func (s *Server) summarize(w http.ResponseWriter, r *http.Request) {
	var req models.SummaryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	result, err := s.agileService.Summarize(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"summary": result})
}

func (s *Server) generatePollOptions(w http.ResponseWriter, r *http.Request) {
	var req models.PollGenerationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	result, err := s.agileService.GeneratePollOptions(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"options": result})
}

func (s *Server) sentiment(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		TeamID string `json:"team_id"`
		Text   string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	result, err := s.agileService.Sentiment(r.Context(), payload.TeamID, payload.Text)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"sentiment": result})
}

func (s *Server) ingestIntegrationEvent(w http.ResponseWriter, r *http.Request) {
	var event models.IntegrationEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := s.dispatcher.Ingest(r.Context(), event); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	respondJSON(w, http.StatusAccepted, map[string]string{"status": "ingested"})
}

func respondJSON(w http.ResponseWriter, code int, payload any) {
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(payload)
}

func withJSONContentType(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}
