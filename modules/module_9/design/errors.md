## 1. Error Response Structure
|Field|Description|Example|
|-----|-----------|-------|
|code|A machine-readable error code.|INVALID_INPUT|
|message|A human-readable error message.|The supplied input is invalid.|



## 2. Error Categories
### Invalid Input
An operation receives input that does not satisfy its requirements.

INVALID_INPUT

### Record Not Found

An operation attempts to access a job that does not exist.

JOB_NOT_FOUND

### Conflict

An operation cannot be completed because the requested change conflicts with the current state of a record.

JOB_CONFLICT

### Internal Service Failure

The DB Service cannot complete an operation because of an unexpected internal failure.

INTERNAL_ERROR

### Authorization Failure

Client is not authorized to perform the operation.

AUTH_FAILED

## 3. Create Job Errors



| Condition | Proposed error |
|---|---|
| Fingerprint is missing or invalid | `INVALID_INPUT` |
| Persistence operation fails | `INTERNAL_ERROR` |
| A uniqueness conflict cannot be resolved safely | `JOB_CONFLICT` |

## 4. Find by Fingerprint Errors


| Condition | Proposed error |
|---|---|
| Fingerprint is missing or invalid | `INVALID_INPUT` |
| Persistence operation fails | `INTERNAL_ERROR` |


## 5. Get Job Errors


| Condition | Proposed error |
|---|---|
| Job ID is missing or invalid | `INVALID_INPUT` |
| Job does not exist | `JOB_NOT_FOUND` |
| Persistence operation fails | `INTERNAL_ERROR` |

## 6. Update Job Errors


| Condition | Proposed error |
|---|---|
| Job ID or status is missing or invalid | `INVALID_INPUT` |
| Job does not exist | `JOB_NOT_FOUND` |
| Requested update conflicts with the job's current state | `JOB_CONFLICT` |
| Persistence operation fails | `INTERNAL_ERROR` |

## 7. HTTP Status Mapping


| Error category | Suggested HTTP status |
|---|---:|
| Invalid input | 400 Bad Request |
| Record not found | 404 Not Found |
| Conflict | 409 Conflict |
| Internal service failure | 500 Internal Server Error |
| Unauthenticated request | 401 Unauthorized |
| Unauthorized operation | 403 Forbidden |


## 8. Job Errors Versus Operation Errors

<!--
Explain the difference between an error returned by a DB Service
operation and error information stored against a job.
-->

## 9. Outstanding Design Decisions

<!--
Record unresolved questions about validation, status transitions,
concurrency, error details, and authentication.
-->