package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"
)

const (
	maxBodyBytes = 1 << 20
	userIDHeader = "UserId"
)

func PositiveID(value string) (int64, bool) {
	id, err := strconv.ParseInt(value, 10, 64)
	return id, err == nil && id > 0
}

func UserID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	values := r.Header.Values(userIDHeader)
	if len(values) == 1 {
		if id, ok := PositiveID(values[0]); ok {
			return id, true
		}
	}
	WriteError(w, http.StatusBadRequest, userIDHeader+" должен быть положительным целым числом")
	return 0, false
}

func ReadJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err := decoder.Decode(dst); err != nil {
		WriteError(w, http.StatusBadRequest, "Некорректное тело запроса")
		return false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		WriteError(w, http.StatusBadRequest, "Ожидается одно значение JSON")
		return false
	}
	return true
}

func WriteJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Debug("write JSON response", "error", err)
	}
}

func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, struct {
		Message string `json:"message"`
	}{Message: message})
}

func InternalError(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "handle HTTP request", "method", r.Method, "path", r.URL.Path, "error", err)
	WriteError(w, http.StatusInternalServerError, "Внутренняя ошибка сервиса")
}
