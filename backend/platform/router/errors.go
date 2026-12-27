package router

import "backend/platform/terrors"

// ErrorResponse is the standard JSON envelope for all router-generated errors.
type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

// ErrorBody contains the machine-readable code and human-readable message of an error.
type ErrorBody struct {
	Code    terrors.ErrCode      `json:"code"`
	Message string               `json:"message"`
	Fields  []terrors.FieldError `json:"fields,omitempty"`
}
