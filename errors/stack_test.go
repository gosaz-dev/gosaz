package errors

import (
	stderrors "errors"
	"testing"
)

func innerFailingFunc() error {
	return WithStack(stderrors.New("no such table: widgets"))
}

func outerCallerFunc() error {
	return WithStack(innerFailingFunc())
}

func TestWithStackPreservesInnermostOrigin(t *testing.T) {
	err := outerCallerFunc()
	if err == nil {
		t.Fatal("expected non-nil error")
	}
	if err.Error() != "no such table: widgets" {
		t.Fatalf("Error() = %q, want %q", err.Error(), "no such table: widgets")
	}
	origin := Origin(err)
	if origin == "" {
		t.Fatal("expected non-empty origin")
	}
	if !contains(origin, "innerFailingFunc") {
		t.Fatalf("origin = %q, want innerFailingFunc (innermost stack preserved)", origin)
	}
	stack := StackTrace(err)
	if !contains(stack, "innerFailingFunc") || !contains(stack, "outerCallerFunc") {
		t.Fatalf("stack missing expected frames:\n%s", stack)
	}
}

func TestWithStackNilReturnsNil(t *testing.T) {
	if WithStack(nil) != nil {
		t.Fatal("WithStack(nil) must return nil")
	}
	if StackTrace(nil) != "" || Origin(nil) != "" {
		t.Fatal("StackTrace/Origin(nil) must return empty string")
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
