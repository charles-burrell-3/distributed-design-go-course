package errors

// ServiceError represents an error shared by application components.
type ServiceError struct {
	Code    string
	Message string
}

// Error implements the built-in error interface.
// Return the human-readable message.
func (e ServiceError) Error() string {
	return e.Message
}
