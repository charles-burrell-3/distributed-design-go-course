package contracts
type ScanResult struct {
	Type ViolationType `json:"type"`
	Location FindingLocation `json:"location"`
}
type FindingLocation struct {
	LineNumber int `json:"line_number"`
	StartIndex int `json:"start_index"`
	EndIndex   int `json:"end_index"`
}

type ScanResults struct {
	JobID    string       `json:"job_id"`
	Findings []ScanResult `json:"findings"`
}