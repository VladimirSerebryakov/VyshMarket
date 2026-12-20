package handlers

import (
	"context"
	"errors"
	"net/http"

	"homework4/internal/httpapi"
	"homework4/internal/orders/model"
)

type orderService interface {
	CreateOrder(ctx context.Context, userID, amountKopecks int64, description *string) (model.Order, error)
	ListOrders(ctx context.Context, userID int64) ([]model.Order, error)
	Status(ctx context.Context, userID, orderID int64) (model.OrderStatus, error)
}

type handler struct {
	service orderService
}

func New(service orderService) *http.ServeMux {
	h := handler{service: service}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", h.createOrder)
	mux.HandleFunc("GET /orders", h.listOrders)
	mux.HandleFunc("GET /orders/{order_id}", h.status)
	return mux
}

func (h handler) createOrder(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.UserID(w, r)
	if !ok {
		return
	}
	var request struct {
		AmountKopecks int64   `json:"amount_kopecks"`
		Description   *string `json:"description"`
	}
	if !httpapi.ReadJSON(w, r, &request) {
		return
	}
	order, err := h.service.CreateOrder(r.Context(), userID, request.AmountKopecks, request.Description)
	switch {
	case errors.Is(err, model.ErrInvalidAmount):
		httpapi.WriteError(w, http.StatusBadRequest, "Сумма заказа должна быть положительным числом копеек")
	case errors.Is(err, model.ErrInvalidDescription):
		httpapi.WriteError(w, http.StatusBadRequest, "Укажите корректное описание заказа")
	case err != nil:
		httpapi.InternalError(w, r, err)
	default:
		httpapi.WriteJSON(w, http.StatusCreated, order)
	}
}

func (h handler) listOrders(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.UserID(w, r)
	if !ok {
		return
	}
	orders, err := h.service.ListOrders(r.Context(), userID)
	if err != nil {
		httpapi.InternalError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, orders)
}

func (h handler) status(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.UserID(w, r)
	if !ok {
		return
	}
	orderID, ok := httpapi.PositiveID(r.PathValue("order_id"))
	if !ok {
		httpapi.WriteError(w, http.StatusBadRequest, "Идентификатор заказа должен быть положительным целым числом")
		return
	}
	status, err := h.service.Status(r.Context(), userID, orderID)
	if errors.Is(err, model.ErrOrderNotFound) {
		httpapi.WriteError(w, http.StatusNotFound, "Заказ не найден")
		return
	}
	if err != nil {
		httpapi.InternalError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, status)
}
