package router_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"backend/platform/router"
	"backend/platform/terrors"
)

func TestWriteJSONAndWriteError(t *testing.T) {
	rec := httptest.NewRecorder()
	router.WriteJSON(rec, http.StatusCreated, map[string]string{"hello": "world"})

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", ct)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["hello"] != "world" {
		t.Fatalf("body = %v", body)
	}

	rec = httptest.NewRecorder()
	router.WriteError(rec, terrors.ErrRecordNotFound().Errorf("user not found"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	var envelope router.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode error body: %v", err)
	}
	if envelope.Error.Code != terrors.ErrCodeRecordNotFound ||
		envelope.Error.Message != "user not found" ||
		len(envelope.Error.Fields) != 0 {
		t.Fatalf("envelope = %+v", envelope)
	}

	rec = httptest.NewRecorder()
	router.WriteError(rec, terrors.ErrValidationFailed().
		Fields([]terrors.FieldError{{Field: "email", Code: "email", Message: "must be a valid email address"}}).
		Errorf("request validation failed"))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("validation status = %d, want 422", rec.Code)
	}
	envelope = router.ErrorResponse{}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode validation body: %v", err)
	}
	if envelope.Error.Code != terrors.ErrCodeValidationFailed || len(envelope.Error.Fields) != 1 {
		t.Fatalf("validation envelope = %+v", envelope)
	}
	if envelope.Error.Fields[0].Field != "email" {
		t.Fatalf("field = %+v", envelope.Error.Fields[0])
	}

	// Wrapped terrors still map to their code/status/message.
	rec = httptest.NewRecorder()
	wrapped := fmt.Errorf("outer: %w", terrors.ErrDuplicateRecord().Errorf("already exists"))
	router.WriteError(rec, wrapped)
	if rec.Code != http.StatusConflict {
		t.Fatalf("wrapped status = %d, want 409", rec.Code)
	}
	envelope = router.ErrorResponse{}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode wrapped body: %v", err)
	}
	if envelope.Error.Code != terrors.ErrCodeDuplicateRecord || envelope.Error.Message != "already exists" {
		t.Fatalf("wrapped envelope = %+v", envelope)
	}

	// Non-terrors errors become a generic 500 and never leak details.
	rec = httptest.NewRecorder()
	router.WriteError(rec, fmt.Errorf("secret database password"))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("non-terror status = %d, want 500", rec.Code)
	}
	envelope = router.ErrorResponse{}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode non-terror body: %v", err)
	}
	if envelope.Error.Code != terrors.ErrCodeInternalError || envelope.Error.Message != "internal server error" {
		t.Fatalf("non-terror envelope = %+v", envelope)
	}
	if strings.Contains(rec.Body.String(), "secret") {
		t.Fatalf("response leaked internal error details: %s", rec.Body.String())
	}
}

func TestWriteJSONEncodingBehavior(t *testing.T) {
	rec := httptest.NewRecorder()
	router.WriteJSON(rec, http.StatusOK, map[string]string{"b": "<&>", "a": "x"})

	// Map keys are deterministic and HTML characters are not escaped (v2 defaults).
	want := "{\"a\":\"x\",\"b\":\"<&>\"}\n"
	if rec.Body.String() != want {
		t.Fatalf("body = %q, want %q", rec.Body.String(), want)
	}
}

type testAddress struct {
	City string `json:"city" validate:"required,min=2"`
}

type testCreateUserRequest struct {
	Name    string      `json:"name" validate:"required,min=2,max=50"`
	Email   string      `json:"email" validate:"required,email"`
	Age     int         `json:"age" validate:"gte=18"`
	Role    string      `json:"role" validate:"oneof=admin user"`
	Address testAddress `json:"address"`
}

const validUserJSON = `{"name":"Alice","email":"alice@example.com","age":30,"role":"admin","address":{"city":"Paris"}}`

func TestBindAndValidateSuccess(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(validUserJSON))
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	rec := httptest.NewRecorder()

	got, ok := router.BindAndValidate[testCreateUserRequest](rec, req)
	if !ok {
		t.Fatalf("BindAndValidate failed: status=%d body=%s", rec.Code, rec.Body.String())
	}
	if got.Name != "Alice" || got.Email != "alice@example.com" || got.Age != 30 || got.Role != "admin" || got.Address.City != "Paris" {
		t.Fatalf("decoded request = %+v", got)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("unexpected response body: %q", rec.Body.String())
	}
}

func TestBindAndValidateErrorStatuses(t *testing.T) {
	manyBytes := strings.Repeat("a", int(router.DefaultMaxBodyBytes)+1)

	tests := []struct {
		name        string
		contentType string
		body        string
		wantStatus  int
		wantCode    terrors.ErrCode
	}{
		{
			name:        "missing content type",
			contentType: "",
			body:        validUserJSON,
			wantStatus:  http.StatusUnsupportedMediaType,
			wantCode:    terrors.ErrCodeUnsupportedMediaType,
		},
		{
			name:        "wrong content type",
			contentType: "text/plain",
			body:        validUserJSON,
			wantStatus:  http.StatusUnsupportedMediaType,
			wantCode:    terrors.ErrCodeUnsupportedMediaType,
		},
		{
			name:        "malformed content type",
			contentType: "application/json; charset",
			body:        validUserJSON,
			wantStatus:  http.StatusUnsupportedMediaType,
			wantCode:    terrors.ErrCodeUnsupportedMediaType,
		},
		{
			name:        "malformed json",
			contentType: "application/json",
			body:        `{"name":`,
			wantStatus:  http.StatusBadRequest,
			wantCode:    terrors.ErrCodeInvalidJSON,
		},
		{
			name:        "empty body",
			contentType: "application/json",
			body:        "",
			wantStatus:  http.StatusBadRequest,
			wantCode:    terrors.ErrCodeInvalidJSON,
		},
		{
			name:        "unknown field",
			contentType: "application/json",
			body:        `{"name":"Alice","email":"alice@example.com","age":30,"role":"admin","address":{"city":"Paris"},"extra":1}`,
			wantStatus:  http.StatusBadRequest,
			wantCode:    terrors.ErrCodeInvalidJSON,
		},
		{
			name:        "trailing json value",
			contentType: "application/json",
			body:        validUserJSON + ` {"name":"Bob"}`,
			wantStatus:  http.StatusBadRequest,
			wantCode:    terrors.ErrCodeInvalidJSON,
		},
		{
			name:        "type mismatch",
			contentType: "application/json",
			body:        strings.Replace(validUserJSON, `"age":30`, `"age":"thirty"`, 1),
			wantStatus:  http.StatusBadRequest,
			wantCode:    terrors.ErrCodeInvalidJSON,
		},
		{
			name:        "duplicate object member",
			contentType: "application/json",
			body:        strings.Replace(validUserJSON, `"name":"Alice"`, `"name":"Alice","name":"Bob"`, 1),
			wantStatus:  http.StatusBadRequest,
			wantCode:    terrors.ErrCodeInvalidJSON,
		},
		{
			name:        "case mismatched field name",
			contentType: "application/json",
			body:        strings.Replace(validUserJSON, `"name"`, `"Name"`, 1),
			wantStatus:  http.StatusBadRequest,
			wantCode:    terrors.ErrCodeInvalidJSON,
		},
		{
			name:        "invalid utf8",
			contentType: "application/json",
			body:        strings.Replace(validUserJSON, `"Alice"`, "\"\xff\"", 1),
			wantStatus:  http.StatusBadRequest,
			wantCode:    terrors.ErrCodeInvalidJSON,
		},
		{
			name:        "too large",
			contentType: "application/json",
			body:        `{"name":"` + manyBytes + `"}`,
			wantStatus:  http.StatusRequestEntityTooLarge,
			wantCode:    terrors.ErrCodePayloadTooLarge,
		},
		{
			name:        "validation failure",
			contentType: "application/json",
			body:        `{"name":"A","email":"not-an-email","age":17,"role":"guest","address":{"city":""}}`,
			wantStatus:  http.StatusUnprocessableEntity,
			wantCode:    terrors.ErrCodeValidationFailed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(tt.body))
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}
			rec := httptest.NewRecorder()

			_, ok := router.BindAndValidate[testCreateUserRequest](rec, req)
			if ok {
				t.Fatalf("BindAndValidate succeeded, want failure")
			}
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
				t.Fatalf("Content-Type = %q", ct)
			}
			var envelope router.ErrorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
				t.Fatalf("decode error body: %v; body=%s", err, rec.Body.String())
			}
			if envelope.Error.Code != tt.wantCode {
				t.Fatalf("error code = %q, want %q", envelope.Error.Code, tt.wantCode)
			}
			if envelope.Error.Message == "" {
				t.Fatalf("error message is empty")
			}
		})
	}
}

func TestBindAndValidateValidationFields(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(
		`{"name":"A","email":"not-an-email","age":17,"role":"guest","address":{"city":""}}`,
	))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	_, ok := router.BindAndValidate[testCreateUserRequest](rec, req)
	if ok {
		t.Fatal("BindAndValidate succeeded, want validation failure")
	}

	var envelope router.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode error body: %v", err)
	}
	if envelope.Error.Code != terrors.ErrCodeValidationFailed {
		t.Fatalf("code = %q", envelope.Error.Code)
	}
	if len(envelope.Error.Fields) != 5 {
		t.Fatalf("fields = %+v", envelope.Error.Fields)
	}

	fields := make(map[string]terrors.FieldError, len(envelope.Error.Fields))
	for _, field := range envelope.Error.Fields {
		fields[field.Field] = field
	}

	wantFields := map[string]struct {
		code    string
		message string
	}{
		"name":         {code: "min", message: "must be at least 2 characters"},
		"email":        {code: "email", message: "must be a valid email address"},
		"age":          {code: "gte", message: "must be greater than or equal to 18"},
		"role":         {code: "oneof", message: "must be one of: admin, user"},
		"address.city": {code: "required", message: "is required"},
	}
	for field, want := range wantFields {
		got, exists := fields[field]
		if !exists {
			t.Fatalf("missing validation field %q in %+v", field, envelope.Error.Fields)
		}
		if got.Code != want.code || got.Message != want.message {
			t.Fatalf("field %q = %+v, want code=%q message=%q", field, got, want.code, want.message)
		}
	}
	for _, field := range envelope.Error.Fields {
		if strings.Contains(field.Message, "validation failed") || strings.Contains(field.Message, "testCreateUserRequest") {
			t.Fatalf("leaky validation message: %+v", field)
		}
	}
}

func TestDecodeJSONLowLevelErrors(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		body        string
		wantCode    terrors.ErrCode
	}{
		{"missing content type", "", `{}`, terrors.ErrCodeUnsupportedMediaType},
		{"wrong content type", "application/xml", `{}`, terrors.ErrCodeUnsupportedMediaType},
		{"invalid json", "application/json", `{`, terrors.ErrCodeInvalidJSON},
		{"trailing json", "application/json", `{} {}`, terrors.ErrCodeInvalidJSON},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}
			var dst map[string]any
			err := router.DecodeJSON(httptest.NewRecorder(), req, &dst)
			if !terrors.IsTerrorOfType(err, tt.wantCode) {
				t.Fatalf("err = %v, want terror code %q", err, tt.wantCode)
			}
		})
	}
}

func TestValidateInvalidTargetAndErrorType(t *testing.T) {
	if err := router.Validate("not a struct"); !terrors.IsTerrorOfType(err, terrors.ErrCodeInternalError) {
		t.Fatalf("err = %v, want INTERNAL_ERROR terror", err)
	}

	err := router.Validate(struct {
		Email string `json:"email" validate:"required,email"`
	}{})
	terror, ok := terrors.AsTerror(err)
	if !ok {
		t.Fatalf("err = %T, want terror", err)
	}
	if terror.Code() != terrors.ErrCodeValidationFailed {
		t.Fatalf("code = %q, want %q", terror.Code(), terrors.ErrCodeValidationFailed)
	}
	fields := terror.Fields()
	if len(fields) != 1 || fields[0].Field != "email" || fields[0].Code != "required" {
		t.Fatalf("fields = %+v", fields)
	}

	if err := router.Validate(struct {
		Email string `json:"email" validate:"required,email"`
	}{Email: "a@example.com"}); err != nil {
		t.Fatalf("valid struct returned error: %v", err)
	}
}
