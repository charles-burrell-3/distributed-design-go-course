package contracts

// ScannerSqsMessage represents the message published to the
// Scanner Service's SQS queue.
type ScannerSqsMessage struct {
	JobID string `json:"job_id"`
	Base64Content string `json:"content"`
}