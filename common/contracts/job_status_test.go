package contracts

import (
	"encoding/json"
	"testing"
	"time"
)

func TestJobStatusValues(t *testing.T) {
	tests := []struct {
		name string
		got  JobStatus
		want string
	}{
		{"pending", JobStatusPending, "pending"},
		{"processing", JobStatusProcessing, "processing"},
		{"completed", JobStatusCompleted, "completed"},
		{"failed", JobStatusFailed, "failed"},
	}

	for _, test := range tests {
		if string(test.got) != test.want {
			t.Errorf("%s: expected %q, got %q",
				test.name, test.want, test.got)
		}
	}
}

func TestViolationTypeValues(t *testing.T) {
	tests := []struct {
		name string
		got  ViolationType
		want string
	}{
		{"national ID", ViolationTypeNationalID, "national_id"},
		{"passport", ViolationTypePassportNumber, "passport_number"},
		{"driver license", ViolationTypeDriversLicense, "drivers_license"},
	}

	for _, test := range tests {
		if string(test.got) != test.want {
			t.Errorf("%s: expected %q, got %q",
				test.name, test.want, test.got)
		}
	}
}

func TestScanResultJSON(t *testing.T) {
	result := ScanResult{
		Type: ViolationTypeNationalID,
		Location: FindingLocation{
			LineNumber: 2,
			StartIndex: 10,
			EndIndex:   20,
		},
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("could not marshal ScanResult: %v", err)
	}

	var decoded map[string]json.RawMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("could not decode ScanResult: %v", err)
	}

	if len(decoded) != 2 {
		t.Fatalf("expected exactly 2 top-level properties, got %d", len(decoded))
	}

	var violationType string
	if err := json.Unmarshal(decoded["type"], &violationType); err != nil {
		t.Fatalf("could not decode type: %v", err)
	}
	if violationType != "national_id" {
		t.Errorf("expected type national_id, got %q", violationType)
	}

	var location map[string]int
	if err := json.Unmarshal(decoded["location"], &location); err != nil {
		t.Fatalf("could not decode location: %v", err)
	}

	expected := map[string]int{
		"line_number": 2,
		"start_index": 10,
		"end_index":   20,
	}

	for key, want := range expected {
		if got := location[key]; got != want {
			t.Errorf("expected %s=%d, got %d", key, want, got)
		}
	}

	if _, exists := decoded["value"]; exists {
		t.Error("ScanResult must not expose a PII value")
	}
}

func TestScanResultsJSON(t *testing.T) {
	results := ScanResults{
		JobID: "job-12345",
		Findings: []ScanResult{
			{
				Type: ViolationTypePassportNumber,
				Location: FindingLocation{
					LineNumber: 3,
					StartIndex: 5,
					EndIndex:   15,
				},
			},
		},
	}

	data, err := json.Marshal(results)
	if err != nil {
		t.Fatalf("could not marshal ScanResults: %v", err)
	}

	var decoded struct {
		JobID    string            `json:"job_id"`
		Findings []json.RawMessage `json:"findings"`
	}

	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("could not decode ScanResults: %v", err)
	}

	if decoded.JobID != "job-12345" {
		t.Errorf("expected job_id job-12345, got %q", decoded.JobID)
	}

	if len(decoded.Findings) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(decoded.Findings))
	}

	var finding map[string]json.RawMessage
	if err := json.Unmarshal(decoded.Findings[0], &finding); err != nil {
		t.Fatalf("could not decode finding: %v", err)
	}

	if _, exists := finding["value"]; exists {
		t.Error("findings must not expose PII values")
	}
}

func TestAddJobScanJSON(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	job := AddJobScan{
		JobID:       "job-12345",
		ContentHash: "internal-hash",
		DateCreated: now,
		DateUpdated: now,
		JobStatus:   JobStatusPending,
	}

	data, err := json.Marshal(job)
	if err != nil {
		t.Fatalf("could not marshal AddJobScan: %v", err)
	}

	var decoded map[string]json.RawMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("could not decode AddJobScan: %v", err)
	}

	required := []string{
		"job_id",
		"content_hash",
		"date_created",
		"date_updated",
		"job_status",
	}

	for _, key := range required {
		if _, exists := decoded[key]; !exists {
			t.Errorf("missing JSON property %q", key)
		}
	}

	var status string
	if err := json.Unmarshal(decoded["job_status"], &status); err != nil {
		t.Fatalf("could not decode job_status: %v", err)
	}
	if status != "pending" {
		t.Errorf("expected pending status, got %q", status)
	}
}

func TestJobStatusRequestJSON(t *testing.T) {
	request := JobStatusRequest{JobID: "job-12345"}

	data, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("could not marshal JobStatusRequest: %v", err)
	}

	var decoded map[string]string
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("could not decode JobStatusRequest: %v", err)
	}

	if decoded["job_id"] != "job-12345" {
		t.Errorf("expected job_id job-12345, got %q", decoded["job_id"])
	}
}

func TestJobStatusResultJSON(t *testing.T) {
	result := JobStatusResult{
		JobStatus: JobStatusCompleted,
		ScanResult: ScanResults{
			JobID:    "job-12345",
			Findings: []ScanResult{},
		},
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("could not marshal JobStatusResult: %v", err)
	}

	var decoded struct {
		JobStatus   string          `json:"job_status"`
		ScanResults json.RawMessage `json:"scan_results"`
	}

	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("could not decode JobStatusResult: %v", err)
	}

	if decoded.JobStatus != "completed" {
		t.Errorf("expected completed status, got %q", decoded.JobStatus)
	}

	var scanResults struct {
		JobID    string            `json:"job_id"`
		Findings []json.RawMessage `json:"findings"`
	}

	if err := json.Unmarshal(decoded.ScanResults, &scanResults); err != nil {
		t.Fatalf("could not decode scan_results: %v", err)
	}

	if scanResults.JobID != "job-12345" {
		t.Errorf("expected job_id job-12345, got %q", scanResults.JobID)
	}

	if scanResults.Findings == nil {
		t.Fatal("expected findings to be an empty array, not null")
	}

	if len(scanResults.Findings) != 0 {
		t.Errorf("expected 0 findings, got %d", len(scanResults.Findings))
	}
}

func TestUpdateJobStatusJSON(t *testing.T) {
	update := UpdateJobStatus{
		JobID:     "job-12345",
		JobStatus: JobStatusFailed,
		Detail:    "A dependency was unavailable.",
	}

	data, err := json.Marshal(update)
	if err != nil {
		t.Fatalf("could not marshal UpdateJobStatus: %v", err)
	}

	var decoded map[string]string
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("could not decode UpdateJobStatus: %v", err)
	}

	if decoded["job_id"] != "job-12345" {
		t.Errorf("expected job_id job-12345, got %q", decoded["job_id"])
	}

	if decoded["job_status"] != "failed" {
		t.Errorf("expected failed status, got %q", decoded["job_status"])
	}

	if decoded["detail"] != "A dependency was unavailable." {
		t.Errorf("unexpected detail: %q", decoded["detail"])
	}
}