package errors

import (
	stderrors "errors"
	"fmt"
	"testing"
)

// TestServiceErrorImplementsError verifies that ServiceError
// satisfies Go's built-in error interface.
func TestServiceErrorImplementsError(t *testing.T) {
	var err error = ServiceError{
		Code:    "TEST_ERROR",
		Message: "A test error occurred.",
	}

	if err.Error() != "A test error occurred." {
		t.Errorf("unexpected error message: got %q", err.Error())
	}
}

// TestErrorCodes verifies that the shared error codes have
// the exact values defined by the course contract.
func TestErrorCodes(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"invalid request", CodeInvalidRequest, "INVALID_REQUEST"},
		{"invalid content", CodeInvalidContent, "INVALID_CONTENT"},
		{"unauthorized", CodeUnauthorized, "UNAUTHORIZED"},
		{"forbidden", CodeForbidden, "FORBIDDEN"},
		{"job not found", CodeJobNotFound, "JOB_NOT_FOUND"},
		{"dependency unavailable", CodeDependencyUnavailable, "DEPENDENCY_UNAVAILABLE"},
		{"dependency timeout", CodeDependencyTimeout, "DEPENDENCY_TIMEOUT"},
		{"message publish failed", CodeMessagePublishFailed, "MESSAGE_PUBLISH_FAILED"},
		{"internal error", CodeInternalError, "INTERNAL_ERROR"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.got != test.want {
				t.Errorf("got %q, want %q", test.got, test.want)
			}
		})
	}
}

// TestSpecificErrorConstructors verifies that each constructor
// returns the correct error code and a non-empty message.
func TestSpecificErrorConstructors(t *testing.T) {
	tests := []struct {
		name         string
		constructor  func() ServiceError
		expectedCode string
	}{
		{"invalid request", NewInvalidRequestError, CodeInvalidRequest},
		{"invalid content", NewInvalidContentError, CodeInvalidContent},
		{"job not found", NewJobNotFoundError, CodeJobNotFound},
		{"dependency unavailable", NewDependencyUnavailableError, CodeDependencyUnavailable},
		{"dependency timeout", NewDependencyTimeoutError, CodeDependencyTimeout},
		{"internal error", NewInternalError, CodeInternalError},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.constructor()

			if err.Code != test.expectedCode {
				t.Errorf("got code %q, want %q", err.Code, test.expectedCode)
			}

			if err.Message == "" {
				t.Error("expected a non-empty error message")
			}

			if err.Error() != err.Message {
				t.Errorf("Error() returned %q, want %q", err.Error(), err.Message)
			}
		})
	}
}

// TestServiceErrorWrapping verifies that a ServiceError remains
// discoverable after it has been wrapped with additional context.
func TestServiceErrorWrapping(t *testing.T) {
	original := NewJobNotFoundError()

	wrapped := fmt.Errorf("unable to retrieve job: %w", original)

	var target ServiceError

	if !stderrors.As(wrapped, &target) {
		t.Fatal("expected wrapped error to contain a ServiceError")
	}

	if target.Code != CodeJobNotFound {
		t.Errorf("got code %q, want %q", target.Code, CodeJobNotFound)
	}
}

// TestServiceErrorCanBeWrapped verifies that wrapping preserves
// the original error's message and context.
func TestServiceErrorCanBeWrapped(t *testing.T) {
	original := NewInvalidContentError()
	wrapped := fmt.Errorf("submission failed: %w", original)

	if wrapped.Error() == original.Error() {
		t.Error("expected wrapped error to include additional context")
	}

	if !stderrors.As(wrapped, new(ServiceError)) {
		t.Error("expected wrapped error to preserve the original ServiceError")
	}
}
