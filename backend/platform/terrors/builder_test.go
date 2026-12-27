package terrors

import (
	"errors"
	"testing"
)

func TestBuilder_Errorf(t *testing.T) {
	err := New().Domain("d").Code("c").TraceID("tr").PrincipalID("u").TenantID("t").Errorf("bad %s %d", "thing", 3)

	te := mustTerror(t, err)
	if te.Message() != "bad thing 3" || te.Domain() != "d" || te.Code() != "c" ||
		te.TraceID() != "tr" || te.PrincipalID() != "u" || te.TenantID() != "t" || te.Unwrap() != nil {
		t.Fatalf("fields mismatch: %+v", te)
	}
}

func TestBuilder_Wrap(t *testing.T) {
	base := errors.New("boom")
	err := New().Code("c").Wrap(base)

	if !errors.Is(err, base) {
		t.Fatal("expected wrapped error")
	}
	te := mustTerror(t, err)
	if te.Message() != "" || te.Code() != "c" || te.Error() != "boom" {
		t.Fatalf("unexpected: %+v", te)
	}
}

func TestBuilder_Wrap_NilReturnsNil(t *testing.T) {
	if err := New().Wrap(nil); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestBuilder_Wrapf(t *testing.T) {
	base := errors.New("boom")
	err := New().Wrapf(base, "load user %d", 5)

	if !errors.Is(err, base) {
		t.Fatal("expected wrapped error")
	}
	if err.Error() != "load user 5: boom" {
		t.Fatalf("got %q", err.Error())
	}
}

func TestBuilder_Wrapf_NilReturnsNil(t *testing.T) {
	if err := New().Wrapf(nil, "x"); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestBuilder_LastValueWins(t *testing.T) {
	te := mustTerror(t, New().Code("a").Code("b").Errorf("x"))
	if te.Code() != "b" {
		t.Fatalf("got %q", te.Code())
	}
}

func TestBuilder_ReuseDoesNotMutateBuiltErrors(t *testing.T) {
	b := New().Code("c")
	e1 := mustTerror(t, b.Errorf("first"))
	e2 := mustTerror(t, b.Errorf("second"))

	if e1.Message() != "first" || e2.Message() != "second" {
		t.Fatalf("got %q %q", e1.Message(), e2.Message())
	}
}
