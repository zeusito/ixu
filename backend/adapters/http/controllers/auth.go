package controllers

import (
	"net/http"

	"backend/core/models"
	"backend/core/services/authn"
	"backend/platform/router"
)

type Authentication struct {
	authSvc authn.Service
}

func NewAuth(mux *router.Router, as authn.Service) *Authentication {
	c := &Authentication{
		authSvc: as,
	}

	mux.Post("/v1/auth/otp", c.handleSendOTPEmail)
	mux.Post("/v1/auth/otp/verify", c.handleVerifyOTP)

	return c
}

func (c *Authentication) handleSendOTPEmail(w http.ResponseWriter, r *http.Request) {
	payload, ok := router.BindAndValidate[models.SendOTPRequest](w, r)
	if !ok {
		return
	}

	err := c.authSvc.SendOTP(r.Context(), &payload)
	if err != nil {
		router.WriteError(w, err)
		return
	}

	router.WriteJSON(w, http.StatusOK, map[string]string{"message": "OTP sent successfully"})
}

func (c *Authentication) handleVerifyOTP(w http.ResponseWriter, r *http.Request) {
	payload, ok := router.BindAndValidate[models.VerifyOTPRequest](w, r)
	if !ok {
		return
	}

	resp, err := c.authSvc.VerifyOTP(r.Context(), &payload)
	if err != nil {
		router.WriteError(w, err)
		return
	}

	router.WriteJSON(w, http.StatusOK, resp)
}
