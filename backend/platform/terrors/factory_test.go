package terrors

import "testing"

func TestFactories(t *testing.T) {
	tests := []struct {
		name string
		b    *Builder
		code ErrCode
	}{
		{"New", New(), ""},
		{"NewRecordNotFound", ErrRecordNotFound(), "RECORD_NOT_FOUND"},
		{"NewPreconditionFailed", ErrPreconditionFailed(), "PRECONDITION_FAILED"},
		{"NewUnauthorizedError", ErrUnauthorized(), "UNAUTHORIZED"},
		{"NewForbiddenError", ErrForbidden(), "FORBIDDEN"},
		{"NewOperationFailed", ErrOperationFailed(), "OPERATION_FAILED"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			te := mustTerror(t, tc.b.Errorf("x"))
			if te.Code() != tc.code {
				t.Fatalf("got %q, want %q", te.Code(), tc.code)
			}
		})
	}
}
