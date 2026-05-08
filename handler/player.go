package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"awesomeProject1/usecase"
)

func Register(mux *http.ServeMux, svc *usecase.ChipService) {
	h := &chipHandler{svc: svc}
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/transfer-chips", h.Transfer)
	mux.HandleFunc("/chip-balance/", h.Balance)
	mux.HandleFunc("/transfers/", h.Transfers)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

type chipHandler struct {
	svc *usecase.ChipService
}

type transferRequest struct {
	TransferID   string `json:"transferId"`
	FromPlayerID string `json:"fromPlayerId"`
	ToPlayerID   string `json:"toPlayerId"`
	Amount       int    `json:"amount"`
}

type transferResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type balanceResponse struct {
	PlayerID    string `json:"playerId"`
	ChipBalance int    `json:"chipBalance"`
}

type transferRecord struct {
	TransferID   string    `json:"transferId"`
	FromPlayerID string    `json:"fromPlayerId"`
	ToPlayerID   string    `json:"toPlayerId"`
	Amount       int       `json:"amount"`
	OccurredAt   time.Time `json:"occurredAt"`
}

func transferErrStatus(err error) int {
	switch {
	case errors.Is(err, usecase.ErrPlayerNotFound):
		return http.StatusNotFound
	case errors.Is(err, usecase.ErrSelfTransfer),
		errors.Is(err, usecase.ErrAmountExceedsMax),
		errors.Is(err, usecase.ErrInvalidAmount),
		errors.Is(err, usecase.ErrInsufficientChips):
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}

func (h *chipHandler) Transfer(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req transferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil ||
		req.TransferID == "" || req.FromPlayerID == "" || req.ToPlayerID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(transferResponse{Success: false, Message: "invalid request body"})
		return
	}

	if err := h.svc.Transfer(req.TransferID, req.FromPlayerID, req.ToPlayerID, req.Amount); err != nil {
		w.WriteHeader(transferErrStatus(err))
		json.NewEncoder(w).Encode(transferResponse{Success: false, Message: err.Error()})
		return
	}

	json.NewEncoder(w).Encode(transferResponse{Success: true, Message: "Transfer completed successfully"})
}

func (h *chipHandler) Balance(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	playerID := strings.TrimPrefix(r.URL.Path, "/chip-balance/")
	if playerID == "" {
		http.Error(w, "missing playerId", http.StatusBadRequest)
		return
	}

	bal, err := h.svc.Balance(playerID)
	if err != nil {
		if errors.Is(err, usecase.ErrPlayerNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, "internal error", http.StatusInternalServerError)
		}
		return
	}

	json.NewEncoder(w).Encode(balanceResponse{PlayerID: playerID, ChipBalance: bal})
}

func (h *chipHandler) Transfers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	playerID := strings.TrimPrefix(r.URL.Path, "/transfers/")
	if playerID == "" {
		http.Error(w, "missing playerId", http.StatusBadRequest)
		return
	}

	records, err := h.svc.Transfers(playerID)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	out := make([]transferRecord, len(records))
	for i, r := range records {
		out[i] = transferRecord{
			TransferID:   r.TransferID,
			FromPlayerID: r.FromPlayerID,
			ToPlayerID:   r.ToPlayerID,
			Amount:       r.Amount,
			OccurredAt:   r.OccurredAt,
		}
	}
	json.NewEncoder(w).Encode(out)
}
