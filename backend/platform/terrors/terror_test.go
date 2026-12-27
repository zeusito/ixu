package terrors

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mustTerror(t *testing.T, err error) Terror {
	t.Helper()
	te, ok := AsTerror(err)
	if !ok {
		t.Fatalf("expected Terror, got %T: %v", err, err)
	}
	return te
}

func TestTerror_Error(t *testing.T) {
	base := errors.New("boom")
	tests := []struct {
		name string
		t    Terror
		want string
	}{
		{"msg and err", Terror{msg: "failed", err: base}, "failed: boom"},
		{"msg only", Terror{msg: "failed"}, "failed"},
		{"err only", Terror{err: base}, "boom"},
		{"empty", Terror{}, "unknown error"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.t.Error())
		})
	}
}

type customErr struct{ id int }

func (c *customErr) Error() string { return "custom" }

func TestTerror_Unwrap(t *testing.T) {
	base := errors.New("boom")
	ce := &customErr{id: 7}

	e := Terror{err: base}
	assert.Same(t, base, e.Unwrap())
	require.ErrorIs(t, e, base)
	require.NotErrorIs(t, e, errors.New("other"))

	wrapped := fmt.Errorf("outer: %w", Terror{err: ce})
	var got *customErr
	require.ErrorAs(t, wrapped, &got)
	assert.Equal(t, ce, got)

	assert.NoError(t, (Terror{}).Unwrap())
}

func TestTerror_Getters(t *testing.T) {
	e := Terror{msg: "m", code: "c", traceID: "tr", domain: "d", principalID: "u", tenantID: "t"}
	assert.Equal(t, "m", e.Message())
	assert.Equal(t, ErrCode("c"), e.Code())
	assert.Equal(t, "tr", e.TraceID())
	assert.Equal(t, "d", e.Domain())
	assert.Equal(t, "u", e.PrincipalID())
	assert.Equal(t, "t", e.TenantID())
}

func fullTerror() Terror {
	return Terror{
		err: errors.New("boom"), msg: "failed", code: "C1",
		traceID: "tr", domain: "d", principalID: "u", tenantID: "t",
	}
}

func TestTerror_LogValue_AllFields(t *testing.T) {
	var buf bytes.Buffer
	slog.New(slog.NewTextHandler(&buf, nil)).Error("x", "error", fullTerror())
	out := buf.String()
	for _, s := range []string{
		"error.msg=failed", "error.cause=boom", "error.code=C1", "error.trace_id=tr",
		"error.domain=d", "error.principal_id=u", "error.tenant_id=t",
	} {
		assert.Contains(t, out, s)
	}
}

func TestTerror_LogValue_OmitsEmpty(t *testing.T) {
	attrs := Terror{msg: "only"}.LogValue().Group()
	if assert.Len(t, attrs, 1) {
		assert.Equal(t, "msg", attrs[0].Key)
	}
	assert.Empty(t, Terror{}.LogValue().Group())
}

func TestTerror_LogValue_JSONHandler(t *testing.T) {
	var buf bytes.Buffer
	slog.New(slog.NewJSONHandler(&buf, nil)).Error("x", "error", Terror{msg: "m", code: "c"})
	assert.Contains(t, buf.String(), `"error":{"msg":"m","code":"c"}`)
}

func TestTerror_ToMap(t *testing.T) {
	want := map[string]interface{}{
		"msg": "failed", "cause": "boom", "code": ErrCode("C1"), "trace_id": "tr",
		"domain": "d", "principal_id": "u", "tenant_id": "t",
	}
	assert.Equal(t, want, fullTerror().ToMap())
	assert.Empty(t, (Terror{}).ToMap())
}

func TestTerror_MarshalJSON(t *testing.T) {
	b, err := json.Marshal(fullTerror())
	require.NoError(t, err)
	var got map[string]string
	err = json.Unmarshal(b, &got)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{
		"msg": "failed", "cause": "boom", "code": "C1", "trace_id": "tr",
		"domain": "d", "principal_id": "u", "tenant_id": "t",
	}, got)

	b, err = json.Marshal(struct{ Err Terror }{Terror{code: "c"}})
	require.NoError(t, err)
	assert.JSONEq(t, `{"Err":{"code":"c"}}`, string(b))
}

func TestAsTerror(t *testing.T) {
	direct := Terror{code: "C"}
	got, ok := AsTerror(direct)
	assert.True(t, ok)
	assert.Equal(t, ErrCode("C"), got.Code())

	wrapped := fmt.Errorf("ctx: %w", direct)
	got, ok = AsTerror(wrapped)
	assert.True(t, ok)
	assert.Equal(t, ErrCode("C"), got.Code())

	_, ok = AsTerror(errors.New("plain"))
	assert.False(t, ok)
	_, ok = AsTerror(nil)
	assert.False(t, ok)
}

func TestAsTerror_Pointer(t *testing.T) {
	te := Terror{code: "POINTER", msg: "ptr"}
	got, ok := AsTerror(&te)
	assert.True(t, ok)
	assert.Equal(t, ErrCode("POINTER"), got.Code())
	assert.Equal(t, "ptr", got.Message())

	var ptrErr error = &te
	wrapped := fmt.Errorf("outer: %w", ptrErr)
	got, ok = AsTerror(wrapped)
	assert.True(t, ok)
	assert.Equal(t, ErrCode("POINTER"), got.Code())
}

func TestTerror_Fields(t *testing.T) {
	fields := []FieldError{{Field: "email", Code: "email", Message: "invalid"}}
	te := mustTerror(t, New().Code(ErrCodeValidationFailed).Fields(fields).Errorf("validation"))

	// Mutating the source slice must not affect the built error.
	fields[0].Field = "mutated"
	got := te.Fields()
	assert.Equal(t, []FieldError{{Field: "email", Code: "email", Message: "invalid"}}, got)

	// Mutating the returned slice must not affect the stored fields.
	got[0].Field = "mutated"
	assert.Equal(t, "email", te.Fields()[0].Field)
	assert.Nil(t, (Terror{}).Fields())
}

func TestTerror_FieldsJSONAndLog(t *testing.T) {
	te := mustTerror(t, New().Code(ErrCodeValidationFailed).
		Fields([]FieldError{{Field: "email", Code: "email", Message: "invalid"}}).
		Errorf("validation"))

	assert.Equal(t, []FieldError{{Field: "email", Code: "email", Message: "invalid"}}, te.ToMap()["fields"])
}

func TestHTTPMapping(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		wantStatus  int
		wantCode    ErrCode
		wantMessage string
	}{
		{"not found", ErrRecordNotFound().Errorf("nf"), http.StatusNotFound, ErrCodeRecordNotFound, "nf"},
		{"precondition", ErrPreconditionFailed().Errorf("v"), http.StatusBadRequest, ErrCodePreconditionFailed, "v"},
		{"rate limit", ErrRateLimitExceeded().Errorf("rl"), http.StatusTooManyRequests, ErrCodeRateLimitExceeded, "rl"},
		{"unauthorized", ErrUnauthorized().Errorf("u"), http.StatusUnauthorized, ErrCodeUnauthorized, "u"},
		{"forbidden", ErrForbidden().Errorf("f"), http.StatusForbidden, ErrCodeForbidden, "f"},
		{"operation failed", ErrOperationFailed().Errorf("internal database details"), http.StatusInternalServerError, ErrCodeOperationFailed, "operation failed"},
		{"duplicate", ErrDuplicateRecord().Errorf("d"), http.StatusConflict, ErrCodeDuplicateRecord, "d"},
		{"internal", ErrInternalError().Errorf("internal database details"), http.StatusInternalServerError, ErrCodeInternalError, "internal server error"},
		{"invalid json", ErrInvalidJSON().Errorf("bad json"), http.StatusBadRequest, ErrCodeInvalidJSON, "bad json"},
		{"unsupported media", ErrUnsupportedMediaType().Errorf("ct"), http.StatusUnsupportedMediaType, ErrCodeUnsupportedMediaType, "ct"},
		{"payload too large", ErrPayloadTooLarge().Errorf("big"), http.StatusRequestEntityTooLarge, ErrCodePayloadTooLarge, "big"},
		{"validation", ErrValidationFailed().Errorf("val"), http.StatusUnprocessableEntity, ErrCodeValidationFailed, "val"},
		{"timeout", ErrRequestTimeout().Errorf("slow"), http.StatusGatewayTimeout, ErrCodeRequestTimeout, "slow"},
		{"cors origin", ErrCORSOriginNotAllowed().Errorf("o"), http.StatusForbidden, ErrCodeCORSOriginNotAllowed, "o"},
		{"cors method", ErrCORSMethodNotAllowed().Errorf("m"), http.StatusForbidden, ErrCodeCORSMethodNotAllowed, "m"},
		{"cors header", ErrCORSHeaderNotAllowed().Errorf("h"), http.StatusForbidden, ErrCodeCORSHeaderNotAllowed, "h"},
		{"unknown code", New().Code("WEIRD").Errorf("w"), http.StatusInternalServerError, ErrCodeInternalError, "internal server error"},
		{"no code", New().Errorf("n"), http.StatusInternalServerError, ErrCodeInternalError, "internal server error"},
		{"plain error", errors.New("plain"), http.StatusInternalServerError, ErrCodeInternalError, "internal server error"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			status := HTTPStatus(tc.err)
			assert.Equal(t, tc.wantStatus, status)

			if te, ok := AsTerror(tc.err); ok {
				assert.Equal(t, tc.wantStatus, te.HTTPStatus())
				assert.Equal(t, tc.wantCode, te.HTTPCode())
				assert.Equal(t, tc.wantMessage, te.HTTPMessage())
			}
		})
	}
}

func TestHTTPMessageDefaultsWhenMessageEmpty(t *testing.T) {
	tests := []struct {
		code ErrCode
		want string
	}{
		{ErrCodeRecordNotFound, "resource not found"},
		{ErrCodePreconditionFailed, "precondition failed"},
		{ErrCodeRateLimitExceeded, "rate limit exceeded"},
		{ErrCodeUnauthorized, "unauthorized"},
		{ErrCodeForbidden, "forbidden"},
		{ErrCodeOperationFailed, "operation failed"},
		{ErrCodeDuplicateRecord, "duplicate record"},
		{ErrCodeInternalError, "internal server error"},
		{ErrCodeInvalidJSON, "request body must contain a single valid JSON value"},
		{ErrCodeUnsupportedMediaType, "Content-Type must be application/json"},
		{ErrCodePayloadTooLarge, "request body is too large"},
		{ErrCodeValidationFailed, "request validation failed"},
		{ErrCodeRequestTimeout, "request timed out"},
		{ErrCodeCORSOriginNotAllowed, "origin is not allowed"},
		{ErrCodeCORSMethodNotAllowed, "requested method is not allowed"},
		{ErrCodeCORSHeaderNotAllowed, "requested header is not allowed"},
	}
	for _, tc := range tests {
		t.Run(string(tc.code), func(t *testing.T) {
			te := mustTerror(t, New().Code(tc.code).Wrap(errors.New("cause")))
			assert.Equal(t, tc.want, te.HTTPMessage())
		})
	}

	// Message can be explicitly set for a known code.
	te := mustTerror(t, ErrRecordNotFound().Errorf("custom"))
	assert.Equal(t, "custom", te.HTTPMessage())
}
