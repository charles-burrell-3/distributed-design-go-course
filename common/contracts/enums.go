package contracts
type JobStatus string
type ViolationType string

const (
    JobStatusPending    JobStatus = "pending"
    JobStatusProcessing JobStatus = "processing"
    JobStatusCompleted JobStatus = "completed"
    JobStatusFailed    JobStatus = "failed"
)

const (
    ViolationTypeNationalID ViolationType = "national_id"
    ViolationTypePassportNumber ViolationType = "passport_number"
    ViolationTypeDriversLicense ViolationType = "drivers_license"
    
)
