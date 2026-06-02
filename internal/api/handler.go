package api

import (
	"context"
	"diplom/internal/model"
	"diplom/internal/storage"
	"encoding/json"
	"log"
	"net/http"
)

type Handler struct {
	repo       storage.Repository
	collectors []interface {
		Fetch() ([]model.MarketData, error)
	}
}

func NewHandler(repo storage.Repository, collectors ...interface {
	Fetch() ([]model.MarketData, error)
}) *Handler {
	return &Handler{
		repo:       repo,
		collectors: collectors,
	}
}

// GET /api/v1/quotes?symbol=BTC
func (h *Handler) GetQuotes(w http.ResponseWriter, r *http.Request) {
	symbol := r.URL.Query().Get("symbol")
	if symbol == "" {
		http.Error(w, `{"error":"symbol обязателен"}`, http.StatusBadRequest)
		return
	}

	data, err := h.repo.GetBySymbol(context.Background(), symbol)
	if err != nil {
		log.Printf("GetQuotes error: %v", err)
		http.Error(w, `{"error":"ошибка получения данных"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// POST /api/v1/collect
func (h *Handler) TriggerCollect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"метод не поддерживается"}`, http.StatusMethodNotAllowed)
		return
	}

	go func() {
		for _, c := range h.collectors {
			data, err := c.Fetch()
			if err != nil {
				log.Printf("TriggerCollect error: %v", err)
				continue
			}
			for _, d := range data {
				if err := h.repo.Save(context.Background(), d); err != nil {
					log.Printf("TriggerCollect save error: %v", err)
				}
			}
		}
	}()

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"сбор запущен"}`))
}

// GET /api/v1/analysis?symbol=BTC
func (h *Handler) GetAnalysis(w http.ResponseWriter, r *http.Request) {
	symbol := r.URL.Query().Get("symbol")
	if symbol == "" {
		http.Error(w, `{"error":"symbol обязателен"}`, http.StatusBadRequest)
		return
	}

	data, err := h.repo.GetAnalysis(context.Background(), symbol)
	if err != nil {
		http.Error(w, `{"error":"ошибка получения данных"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
