package contracts

import (
    "encoding/json"
    "testing"
)

func TestJobScanRequestFields(t *testing.T) {
    request := JobScanRequest{
        Base64Content: "encoded-content",
        ContentHash:   "content-fingerprint",
    }

    if request.Base64Content != "encoded-content" {
        t.Errorf("unexpected Base64Content: %s", request.Base64Content)
    }

    if request.ContentHash != "content-fingerprint" {
        t.Errorf("unexpected ContentHash: %s", request.ContentHash)
    }
}

func TestJobScanRequestJSON(t *testing.T) {
    request := JobScanRequest{
        Base64Content: "encoded-content",
        ContentHash:   "content-fingerprint",
    }

    data, err := json.Marshal(request)
    if err != nil {
        t.Fatalf("failed to marshal request: %v", err)
    }

    var result map[string]interface{}
    if err := json.Unmarshal(data, &result); err != nil {
        t.Fatalf("failed to unmarshal request JSON: %v", err)
    }

    if result["content"] != "encoded-content" {
        t.Errorf("expected content property, got %v", result["content"])
    }

    if result["content_hash"] != "content-fingerprint" {
        t.Errorf("expected content_hash property, got %v", result["content_hash"])
    }
}

func TestJobScanResponseJSON(t *testing.T) {
    response := JobScanResponse{
        JobID: "job-12345",
    }

    data, err := json.Marshal(response)
    if err != nil {
        t.Fatalf("failed to marshal response: %v", err)
    }

    var result map[string]interface{}
    if err := json.Unmarshal(data, &result); err != nil {
        t.Fatalf("failed to unmarshal response JSON: %v", err)
    }

    if result["job_id"] != "job-12345" {
        t.Errorf("expected job_id property, got %v", result["job_id"])
    }
}

func TestScannerSqsMessageJSON(t *testing.T) {
    message := ScannerSqsMessage{
        JobID:        "job-12345",
        Base64Content: "encoded-content",
    }

    data, err := json.Marshal(message)
    if err != nil {
        t.Fatalf("failed to marshal Scanner message: %v", err)
    }

    var result map[string]interface{}
    if err := json.Unmarshal(data, &result); err != nil {
        t.Fatalf("failed to unmarshal Scanner message JSON: %v", err)
    }

    if result["job_id"] != "job-12345" {
        t.Errorf("expected job_id property, got %v", result["job_id"])
    }

    if result["content"] != "encoded-content" {
        t.Errorf("expected content property, got %v", result["content"])
    }

    if _, exists := result["content_hash"]; exists {
        t.Error("Scanner message must not contain content_hash")
    }

    if _, exists := result["country_code"]; exists {
        t.Error("Scanner message must not contain country_code")
    }
}