package terrors

import (
	"encoding/json"
	"errors"
	"log/slog"
)

type ErrCode string

// FieldError describes a validation failure for a single request field.
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Terror represents a structured error with additional context such as traceID, principalID, and tenantID.
type Terror struct {
	err  error
	msg  string
	code ErrCode

	traceID     string
	domain      string
	principalID string
	tenantID    string

	fields []FieldError
}

// Error implements the error interface.
func (t Terror) Error() string {
	switch {
	case t.msg != "" && t.err != nil:
		return t.msg + ": " + t.err.Error()
	case t.msg != "":
		return t.msg
	case t.err != nil:
		return t.err.Error()
	}
	return "unknown error"
}

// Unwrap returns the underlying error for use with errors.Is/As.
func (t Terror) Unwrap() error { return t.err }

// Message returns the human-readable message.
func (t Terror) Message() string { return t.msg }

// Code returns the error code.
func (t Terror) Code() ErrCode { return t.code }

// TraceID returns the trace ID.
func (t Terror) TraceID() string { return t.traceID }

// PrincipalID returns the principal ID.
func (t Terror) PrincipalID() string { return t.principalID }

// TenantID returns the tenant ID.
func (t Terror) TenantID() string { return t.tenantID }

// Domain returns the domain.
func (t Terror) Domain() string { return t.domain }

// Fields returns a copy of the validation field errors.
func (t Terror) Fields() []FieldError {
	if len(t.fields) == 0 {
		return nil
	}
	return append([]FieldError(nil), t.fields...)
}

// LogValue implements slog.LogValuer so all fields are logged as a group.
func (t Terror) LogValue() slog.Value {
	attrs := make([]slog.Attr, 0, 7)
	if t.msg != "" {
		attrs = append(attrs, slog.String("msg", t.msg))
	}
	if t.err != nil {
		attrs = append(attrs, slog.String("cause", t.err.Error()))
	}
	if t.code != "" {
		attrs = append(attrs, slog.String("code", string(t.code)))
	}
	if t.traceID != "" {
		attrs = append(attrs, slog.String("trace_id", t.traceID))
	}
	if t.domain != "" {
		attrs = append(attrs, slog.String("domain", t.domain))
	}
	if t.principalID != "" {
		attrs = append(attrs, slog.String("principal_id", t.principalID))
	}
	if t.tenantID != "" {
		attrs = append(attrs, slog.String("tenant_id", t.tenantID))
	}
	if len(t.fields) > 0 {
		attrs = append(attrs, slog.Any("fields", t.fields))
	}
	return slog.GroupValue(attrs...)
}

// MarshalJSON implements the json.Marshaler interface.
// This allows Terror to be directly serialized to JSON.
func (t Terror) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.ToMap())
}

// ToMap converts the Terror to a map for JSON serialization.
func (t Terror) ToMap() map[string]interface{} {
	m := make(map[string]interface{})
	if t.msg != "" {
		m["msg"] = t.msg
	}
	if t.err != nil {
		m["cause"] = t.err.Error()
	}
	if t.code != "" {
		m["code"] = t.code
	}
	if t.traceID != "" {
		m["trace_id"] = t.traceID
	}
	if t.domain != "" {
		m["domain"] = t.domain
	}
	if t.principalID != "" {
		m["principal_id"] = t.principalID
	}
	if t.tenantID != "" {
		m["tenant_id"] = t.tenantID
	}
	if len(t.fields) > 0 {
		m["fields"] = t.fields
	}
	return m
}

// AsTerror attempts to cast an error to a Terror.
func AsTerror(err error) (Terror, bool) {
	if err == nil {
		return Terror{}, false
	}

	var e Terror
	if errors.As(err, &e) {
		return e, true
	}
	var ep *Terror
	if errors.As(err, &ep) && ep != nil {
		return *ep, true
	}
	return Terror{}, false
}

// IsTerrorOfType reports whether err is or wraps a Terror with the given code.
func IsTerrorOfType(err error, code ErrCode) bool {
	if e, ok := AsTerror(err); ok {
		return e.Code() == code
	}
	return false
}
