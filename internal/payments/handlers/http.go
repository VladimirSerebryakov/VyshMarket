package handlers

import (
	"context"
	"errors"
	"net/http"

	"homework4/internal/httpapi"
	"homework4/internal/payments/model"
)

type accountService interface {
	CreateAccount(ctx context.Context, userID int64) (model.Account, error)
	TopUpAccount(ctx context.Context, userID, amountKopecks int64) (model.Account, error)
	Balance(ctx context.Context, userID int64) (model.Account, error)
}

type handler struct {
	service accountService
}

func New(service accountService) *http.ServeMux {
	h := handler{service: service}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /accounts", h.createAccount)
	mux.HandleFunc("POST /accounts/top-up", h.topUpAccount)
	mux.HandleFunc("GET /accounts/balance", h.balance)
	return mux
}

func (h handler) createAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.UserID(w, r)
	if !ok {
		return
	}
	account, err := h.service.CreateAccount(r.Context(), userID)
	if err != nil {
		writeAccountError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, account)
}

func (h handler) topUpAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.UserID(w, r)
	if !ok {
		return
	}
	var request struct {
		AmountKopecks int64 `json:"amount_kopecks"`
	}
	if !httpapi.ReadJSON(w, r, &request) {
		return
	}
	account, err := h.service.TopUpAccount(r.Context(), userID, request.AmountKopecks)
	if err != nil {
		writeAccountError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, account)
}

func (h handler) balance(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.UserID(w, r)
	if !ok {
		return
	}
	account, err := h.service.Balance(r.Context(), userID)
	if err != nil {
		writeAccountError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, account)
}

func writeAccountError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, model.ErrAccountExists):
		httpapi.WriteError(w, http.StatusConflict, "У пользователя уже есть счёт")
	case errors.Is(err, model.ErrAccountNotFound):
		httpapi.WriteError(w, http.StatusNotFound, "У пользователя ещё нет счёта")
	case errors.Is(err, model.ErrBalanceOverflow):
		httpapi.WriteError(w, http.StatusBadRequest, "После пополнения баланс превысит допустимый максимум")
	case errors.Is(err, model.ErrInvalidAmount):
		httpapi.WriteError(w, http.StatusBadRequest, "Сумма пополнения должна быть положительным числом копеек")
	default:
		httpapi.InternalError(w, r, err)
	}
}
