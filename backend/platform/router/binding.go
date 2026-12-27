package router

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"

	"backend/platform/terrors"
)

// DefaultMaxBodyBytes is the default maximum size of a JSON request body: 1 MiB.
const DefaultMaxBodyBytes int64 = 1 << 20

var defaultValidator = newValidator()

func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			return field.Name
		}
		return name
	})
	return v
}

// Validator returns the package-level validator instance.
//
// It is safe for concurrent use once configured. Register custom validations
// before the server starts serving requests.
func Validator() *validator.Validate {
	return defaultValidator
}

// DecodeJSON strictly decodes a single JSON value from r.Body into dst.
//
// It requires Content-Type: application/json, rejects unknown fields, limits the
// body to DefaultMaxBodyBytes, and rejects trailing JSON values.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	if err := requireJSONContentType(r); err != nil {
		return err
	}
	if r.ContentLength > DefaultMaxBodyBytes {
		return terrors.ErrPayloadTooLarge().Errorf("request body is too large")
	}
	if r.Body == nil {
		return terrors.ErrInvalidJSON().Errorf("request body must contain a single valid JSON value")
	}

	body := http.MaxBytesReader(w, r.Body, DefaultMaxBodyBytes)
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return classifyDecodeError(err)
	}

	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return terrors.ErrInvalidJSON().Errorf("request body must contain a single valid JSON value")
		}
		return classifyDecodeError(err)
	}
	return nil
}

// Validate validates v using its `validate` struct tags.
//
// Field validation failures return a Terror with code VALIDATION_FAILED and
// structured field details. Invalid validation targets are treated as internal
// errors.
func Validate(v any) error {
	err := defaultValidator.Struct(v)
	if err == nil {
		return nil
	}

	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		fields := make([]terrors.FieldError, 0, len(validationErrs))
		for _, fieldErr := range validationErrs {
			fields = append(fields, terrors.FieldError{
				Field:   fieldPath(fieldErr),
				Code:    fieldErr.Tag(),
				Message: validationMessage(fieldErr),
			})
		}
		return terrors.ErrValidationFailed().Fields(fields).Errorf("request validation failed")
	}

	return terrors.ErrInternalError().Wrapf(err, "internal server error")
}

// BindAndValidate decodes a JSON body into a new T and validates it.
//
// On failure it writes the standardized error response and returns false; on
// success it writes nothing and returns the decoded, validated value.
func BindAndValidate[T any](w http.ResponseWriter, r *http.Request) (T, bool) {
	var dst T
	if err := DecodeJSON(w, r, &dst); err != nil {
		WriteError(w, err)
		return dst, false
	}
	if err := Validate(dst); err != nil {
		WriteError(w, err)
		return dst, false
	}
	return dst, true
}

func requireJSONContentType(r *http.Request) error {
	raw := r.Header.Get("Content-Type")
	if raw == "" {
		return terrors.ErrUnsupportedMediaType().Errorf("Content-Type must be application/json")
	}
	mediaType, _, err := mime.ParseMediaType(raw)
	if err != nil {
		return terrors.ErrUnsupportedMediaType().Errorf("Content-Type must be application/json")
	}
	if mediaType != "application/json" {
		return terrors.ErrUnsupportedMediaType().Errorf("Content-Type must be application/json")
	}
	return nil
}

func classifyDecodeError(err error) error {
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		return terrors.ErrPayloadTooLarge().Errorf("request body is too large")
	}
	return terrors.ErrInvalidJSON().Wrapf(err, "request body must contain a single valid JSON value")
}

func fieldPath(fieldErr validator.FieldError) string {
	namespace := fieldErr.Namespace()
	if _, rest, ok := strings.Cut(namespace, "."); ok && rest != "" {
		return rest
	}
	return fieldErr.Field()
}

func validationMessage(fieldErr validator.FieldError) string {
	tag := fieldErr.Tag()
	param := fieldErr.Param()

	switch tag {
	case "required", "required_if", "required_unless", "required_with", "required_with_all", "required_without", "required_without_all":
		return "is required"
	case "email":
		return "must be a valid email address"
	case "url":
		return "must be a valid URL"
	case "uri":
		return "must be a valid URI"
	case "urn_rfc2141":
		return "must be a valid URN"
	case "uuid":
		return "must be a valid UUID"
	case "hostname", "hostname_rfc1123":
		return "must be a valid hostname"
	case "ip":
		return "must be a valid IP address"
	case "ipv4":
		return "must be a valid IPv4 address"
	case "ipv6":
		return "must be a valid IPv6 address"
	case "e164":
		return "must be a valid E.164 phone number"
	case "oneof":
		values := strings.Fields(param)
		return "must be one of: " + strings.Join(values, ", ")
	case "min":
		return "must be at least " + withUnit(param, fieldErr.Kind())
	case "max":
		return "must be at most " + withUnit(param, fieldErr.Kind())
	case "len":
		return "must be exactly " + withUnit(param, fieldErr.Kind())
	case "gte":
		return "must be greater than or equal to " + param
	case "lte":
		return "must be less than or equal to " + param
	case "gt":
		return "must be greater than " + param
	case "lt":
		return "must be less than " + param
	case "eq":
		return "must equal " + param
	case "ne":
		return "must not equal " + param
	case "alpha":
		return "must contain only letters"
	case "alphanum":
		return "must contain only letters and numbers"
	case "numeric":
		return "must contain only numbers"
	case "lowercase":
		return "must be lowercase"
	case "uppercase":
		return "must be uppercase"
	case "contains":
		return "must contain " + param
	case "excludes":
		return "must not contain " + param
	case "startswith":
		return "must start with " + param
	case "endswith":
		return "must end with " + param
	case "eqfield":
		return "must equal " + param
	case "nefield":
		return "must not equal " + param
	case "datetime":
		return "must be a valid datetime"
	default:
		return "is invalid"
	}
}

func withUnit(param string, kind reflect.Kind) string {
	switch kind {
	case reflect.String:
		return param + " characters"
	case reflect.Slice, reflect.Map, reflect.Array:
		return param + " items"
	default:
		return param
	}
}
