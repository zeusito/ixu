package terrors

import "fmt"

// Builder constructs a Terror using a fluent API.
type Builder struct {
	t Terror
}

// Wrap sets the underlying error.
func (b *Builder) Wrap(err error) error {
	if err == nil {
		return nil
	}

	b.t.err = err
	return b.build()
}

// Wrapf sets the underlying error and formats the message.
func (b *Builder) Wrapf(err error, format string, args ...any) error {
	if err == nil {
		return nil
	}

	b.t.err = err
	b.t.msg = fmt.Errorf(format, args...).Error()
	return b.build()
}

// Errorf sets the human-readable message.
func (b *Builder) Errorf(format string, args ...any) error {
	b.t.msg = fmt.Errorf(format, args...).Error()
	return b.build()
}

// Domain sets the domain.
func (b *Builder) Domain(domain string) *Builder {
	b.t.domain = domain
	return b
}

// Code sets the error code.
func (b *Builder) Code(code ErrCode) *Builder {
	b.t.code = code
	return b
}

// TraceID sets the trace ID.
func (b *Builder) TraceID(traceID string) *Builder {
	b.t.traceID = traceID
	return b
}

// PrincipalID sets the principal ID.
func (b *Builder) PrincipalID(principalID string) *Builder {
	b.t.principalID = principalID
	return b
}

// TenantID sets the tenant ID.
func (b *Builder) TenantID(tenantID string) *Builder {
	b.t.tenantID = tenantID
	return b
}

// Fields sets structured validation field errors.
func (b *Builder) Fields(fields []FieldError) *Builder {
	b.t.fields = append([]FieldError(nil), fields...)
	return b
}

// build returns a new Terror with the configured values.
func (b *Builder) build() error {
	return b.t
}
