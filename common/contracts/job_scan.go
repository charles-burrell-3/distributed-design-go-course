package contracts

// JobScanRequest represents the content and internal fingerprint
// used during the job creation and duplicate-detection workflow.
type JobScanRequest struct {
	Base64Content string `json:"content"`
	ContentHash   string `json:"content_hash"`
}

// JobScanResponse represents the response from a job creation
// or retrieval operation.
type JobScanResponse struct {
	JobID string `json:"job_id"`
}