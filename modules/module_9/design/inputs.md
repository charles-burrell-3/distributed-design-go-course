# Operations

| Operation | Purpose |
|---|---|
| Create job | Create a new job record using its fingerprint, or identify an existing job if the fingerprint already exists |
| Find by fingerprint | Find an existing job using its fingerprint and return only its job ID |
| Get job | Retrieve a job, including its status, results, and error information |
| Update job | Update a job's status and, when supplied, its error and scan results |

# DB Service Inputs

## 1. Create Job


| Field | Type | Required | Description |
|---|---|---|---|
| `fingerprint` | string | Yes | Unique fingerprint identifying the submitted content |

- Validation requirements: fingerprint must be present
- Duplicate fingerprint behavior: if the fingerprint already exists, return the existing job ID
- Concurrent creation behavior: if multiple clients create jobs with the same fingerprint at the same time, the behavior is undefined

## 2. Find by Fingerprint


| Field | Type | Required | Description |
|---|---|---|---|
| `fingerprint` | string | Yes | Unique fingerprint identifying the submitted content |

- Validation requirements: job ID must be present
- Behavior when the job does not exist: return an error

## 3. Get Job


| Field | Type | Required | Description |
|---|---|---|---|
| `job_id` | string | Yes | Unique job ID identifying the submitted content |

- Validation requirements: job ID must be present
- Behavior when the job does not exist: return an error

## 4. Update Job


| Field | Type | Required | Description |
|---|---|---|---|
| `job_id` | string | Yes | Identifier of the job to update |
| `status` | string | Yes | New job status |
| `error` | object | No | Error information associated with the job |
| `results` | object | No | Scan results associated with the job |

- Valid status values: pending, running, completed, failed
- Results structure: contains the scan results as a list called `findings`.
- Error structure requirements: contains an error code and an error message.
- Behavior when optional fields are omitted
    - results and errors are always omitted when initially creating a job
    - results and errors are only set when the job is completed or failed
    - completed jobs have results and no error info
    - failed jobs have no results and error info
- Valid status transitions:
    - pending -> running
    - running -> completed
    - running -> failed

## 5. Validation Rules

<!--
Summarize common validation rules and any rules specific to individual operations.
-->

## 6. Outstanding Design Decisions

<!--
List any unresolved questions that must be addressed before the API contract is finalized.
-->