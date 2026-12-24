package errors

// newServiceError constructs a ServiceError using the default message for code.
func newServiceError(code string) ServiceError {
	return ServiceError{
		Code:    code,
		Message: ErrorMessages[code],
	}
}

// NewInvalidRequestError creates a ServiceError indicating the request is invalid.
func NewInvalidRequestError() ServiceError {
	return newServiceError(CodeInvalidRequest)
}

// NewInvalidContentError creates a ServiceError indicating submitted content is invalid.
func NewInvalidContentError() ServiceError {
	return newServiceError(CodeInvalidContent)
}

// NewJobNotFoundError creates a ServiceError indicating that
// the requested job could not be found.
func NewJobNotFoundError() ServiceError {
	return newServiceError(CodeJobNotFound)
}

// NewDependencyUnavailableError creates a ServiceError indicating a required
// dependency is unavailable.
func NewDependencyUnavailableError() ServiceError {
	return newServiceError(CodeDependencyUnavailable)
}

// NewDependencyTimeoutError creates a ServiceError indicating a required
// dependency timed out.
func NewDependencyTimeoutError() ServiceError {
	return newServiceError(CodeDependencyTimeout)
}

// NewInternalError creates a ServiceError indicating an unexpected internal error.
func NewInternalError() ServiceError {
	return newServiceError(CodeInternalError)
}
