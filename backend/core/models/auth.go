package models

type SendOTPRequest struct {
	Email string `json:"email" validate:"required,email,max=255"`
}

// VerifyOTPRequest is the request body for verifying the OTP code.
// Client metadata is captured from the request by the HTTP layer, never trusted from the body.
type VerifyOTPRequest struct {
	Email     string `json:"email" validate:"required,email,max=255"`
	Code      string `json:"code" validate:"required,len=6"`
	IPAddress string `json:"-"`
	UserAgent string `json:"-"`
}

type SignInResponse struct {
	Token     string `json:"token"`
	ExpiresIn int    `json:"expiresIn"`
}
