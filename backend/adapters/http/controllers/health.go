package controllers

import (
	"backend/platform/router"
	"net/http"
)

type HealthCheck struct {
}

func NewHealthCheck(mux *router.Router) *HealthCheck {
	h := &HealthCheck{}

	mux.Get("/health/liveness", h.handleLiveness)

	return h
}

func (h *HealthCheck) handleLiveness(w http.ResponseWriter, r *http.Request) {
	router.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
