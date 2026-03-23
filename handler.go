package main

import (
	"encoding/json"
	"errors"
	"net/http"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.health)
	mux.HandleFunc("/weather", h.weather)
	return mux
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (h *Handler) weather(w http.ResponseWriter, r *http.Request) {
	cep := r.URL.Query().Get("cep")

	result, err := h.service.GetWeatherByCEP(r.Context(), cep)
	if err != nil {
		switch {
		case errors.Is(err, errInvalidZipcode):
			http.Error(w, errInvalidZipcode.Error(), http.StatusUnprocessableEntity)
		case errors.Is(err, errZipcodeNotFound):
			http.Error(w, errZipcodeNotFound.Error(), http.StatusNotFound)
		default:
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(result)
}
