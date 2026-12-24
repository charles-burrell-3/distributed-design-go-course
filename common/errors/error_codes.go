package errors

// Shared error codes used across application components.
const (
	// CodeInvalidRequest indicates the request does not meet the expected contract.
	CodeInvalidRequest = "INVALID_REQUEST"

	// CodeInvalidContent indicates submitted content is invalid.
	CodeInvalidContent = "INVALID_CONTENT"

	// CodeUnauthorized indicates authentication is missing or invalid.
	CodeUnauthorized = "UNAUTHORIZED"

	// CodeForbidden indicates the caller is not permitted to perform the operation.
	CodeForbidden = "FORBIDDEN"

	// CodeJobNotFound indicates the requested job does not exist.
	CodeJobNotFound = "JOB_NOT_FOUND"

	// CodeDependencyUnavailable indicates a required service or dependency is unavailable.
	CodeDependencyUnavailable = "DEPENDENCY_UNAVAILABLE"

	// CodeDependencyTimeout indicates a required service did not respond in time.
	CodeDependencyTimeout = "DEPENDENCY_TIMEOUT"

	// CodeMessagePublishFailed indicates a message could not be published.
	CodeMessagePublishFailed = "MESSAGE_PUBLISH_FAILED"

	// CodeInternalError indicates an unexpected application error occurred.
	CodeInternalError = "INTERNAL_ERROR"
)

// ErrorMessages maps each shared error code to a descriptive human-readable message.
var ErrorMessages = map[string]string{
	CodeInvalidRequest:        "The request does not meet the expected contract.",
	CodeInvalidContent:        "Submitted content is invalid.",
	CodeUnauthorized:          "Authentication is missing or invalid.",
	CodeForbidden:             "The caller is not permitted to perform the operation.",
	CodeJobNotFound:           "The requested job does not exist.",
	CodeDependencyUnavailable: "A required service or dependency is unavailable.",
	CodeDependencyTimeout:     "A required service did not respond in time.",
	CodeMessagePublishFailed:  "A message could not be published.",
	CodeInternalError:         "An unexpected application error occurred.",
}
