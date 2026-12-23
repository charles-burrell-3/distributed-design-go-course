# PIISI Errors

## General Errors

| Status Code | Meaning | Example |
|---|---|---|
| `200 OK` | Request completed successfully | Job submission or retrieval succeeded |
| `400 Bad Request` | Request is malformed or invalid | Invalid JSON or Base64 content |
| `401 Unauthorized` | Authentication failed | Invalid API key |
| `403 Forbidden` | Client lacks permission | Client is not permitted to access a resource |
| `404 Not Found` | Requested resource does not exist | Job ID is unknown |
| `412 Precondition Failed` | Required request condition is missing | Missing `X-API-KEY` header |
| `500 Internal Server Error` | Unexpected internal failure | PIISI encounters an unhandled error |
| `502 Bad Gateway` | An upstream dependency returns an invalid response | Invalid response from DB Service |
| `503 Service Unavailable` | A required dependency is unavailable | DB Service or SQS is unavailable |
| `504 Gateway Timeout` | An upstream dependency does not respond in time | DB Service request times out |

## Error Structure

| Field | Description |
|---|---|
| `code` | A stable, machine-readable identifier for the error |
| `message` | A safe, human-readable explanation |
| `status` | HTTP status code |

## Error Codes

| Error Code | Description |
|---|---|
| `INVALID_REQUEST` | Request body or fields are invalid |
| `INVALID_CONTENT` | Submitted content is not valid Base64 |
| `UNAUTHORIZED` | Authentication failed |
| `FORBIDDEN` | Client does not have permission |
| `JOB_NOT_FOUND` | Requested job does not exist |
| `DEPENDENCY_UNAVAILABLE` | A required service is unavailable |
| `DEPENDENCY_TIMEOUT` | A required service did not respond in time |
| `MESSAGE_PUBLISH_FAILED` | PIISI could not confirm message publication |
| `INTERNAL_ERROR` | An unexpected internal error occurred |

## Examples

### Request Validation Errors
```json
{
    "code": "INVALID_REQUEST",
    "message": "Invalid request body: missing required fields",
    "status": 400
}
```

### Authentication and Authorization Errors
```json
{
    "code": "UNAUTHORIZED",
    "message": "Authentication failed: invalid API key",
    "status": 401
}
```

### DB Service Errors
```json
{
    "code": "DEPENDENCY_UNAVAILABLE",
    "message": "DB Service is unavailable",
    "status": 503
}
```

### SQS Errors
```json
{
    "code": "MESSAGE_PUBLISH_FAILED",
    "message": "Failed to publish message to SQS",
    "status": 500
}
