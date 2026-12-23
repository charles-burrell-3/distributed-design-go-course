# Operations

| Operation | Purpose |
|---|---|
| Create job | Create a new job record using its fingerprint, or identify an existing job if the fingerprint already exists |
| Find by fingerprint | Find an existing job using its fingerprint and return only its job ID |
| Get job | Retrieve a job, including its status, results, and error information |
| Update job | Update a job's status and, when supplied, its error and scan results |

# DB Service Outputs

## 1. Create Job

| Field | Type | Description |
|---|---|---|
| `job_id` | string | Unique identifier for the job |




## 2. Find by Fingerprint

| Field | Type | Description |
|---|---|---|
| `job_id` | string | Unique identifier for the job |

If no matching job is found for the given fingerprint, an empty response is returned with a 204 No Content status.


## 3. Get Job


| Field | Type | Required | Description |
|---|---|---|---|
| `job_id` | string | Yes | Unique job ID identifying the submitted content |
|`status` | string | Yes | Status of the job |
|`results` | object | No | Results of the job |
|`error` | object | No | Error information associated with the job |

If no job is found for the given job ID, a 404 Not Found status is returned.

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

If the update is successful, a 204 No Content status is returned.
If the job ID does not exist, a 404 Not Found status is returned.
If the status transition is invalid, a 400 Bad Request status is returned.

## 5. Validation Rules

<!--
Summarize common validation rules and any rules specific to individual operations.
-->

## 6. Outstanding Design Decisions

<!--
List any unresolved questions that must be addressed before the API contract is finalized.
-->