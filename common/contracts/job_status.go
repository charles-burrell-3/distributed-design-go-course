package contracts

import "time"

// AddJobScan represents the information required to create a job.
type AddJobScan struct {
	JobID string `json:"job_id"`
	ContentHash string `json:"content_hash"`
	DateCreated time.Time `json:"date_created"`
	DateUpdated time.Time `json:"date_updated"`
	JobStatus JobStatus `json:"job_status"`

}

// JobStatusRequest identifies a job for a status lookup.
type JobStatusRequest struct {
	JobID string `json:"job_id"`
}

// JobStatusResult represents the result of a job status lookup.
type JobStatusResult struct {
	JobStatus  JobStatus   `json:"job_status"`
	ScanResult ScanResults `json:"scan_results"`
}

// UpdateJobStatus represents a job status update.
type UpdateJobStatus struct {
	JobID string `json:"job_id"`
	JobStatus JobStatus `json:"job_status"`
    Detail string `json:"detail"`
}