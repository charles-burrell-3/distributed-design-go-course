# PIISI Outputs

## Submit Scan Job Response

### Response Body

| Field | Type | Description |
|---|---|---|
| `job_id` | string | Identifies the job associated with the submitted content. |

### Example Response

```http
HTTP/1.1 201 Created
Content-Type: application/json

{
    "job_id": "dGVzdA=="
}
```

## Retrieve Job Response

### Response Body

| Field | Type | Description |
|---|---|---|
| `job_id` | string | Identifies the job associated with the submitted content. |
| `status` | string | Indicates the status of the job. |
| `results` | array | An array of results associated with the job. |
| `error` | string | An error message if the job failed. |

### Example Responses

#### Pending
```http
HTTP/1.1 200 OK
Content-Type: application/json

{
  "job_id": "job-12345",
  "status": "pending",
  "results": {
    "findings": []
  },
  "error": {}
}
```

#### Processing
```http
HTTP/1.1 200 OK
Content-Type: application/json

{
  "job_id": "job-12345",
  "status": "processing",
  "results": {
    "findings": []
  },
  "error": {}
}
```

#### Complete (no findings)
```http
HTTP/1.1 200 OK
Content-Type: application/json

{
  "job_id": "job-12345",
  "status": "completed",
  "results": {
    "findings": []
  },
  "error": {}
}
```

#### Complete (findings)
```http
HTTP/1.1 200 OK
Content-Type: application/json

{
  "job_id": "job-12345",
  "status": "completed",
  "results": {
    "findings": [
      {
      "type": "national_id",
      "location": {
        "line_number": 2,
        "start_index": 10,
        "end_index": 20
      }
    },
    {
      "type": "passport_number",
      "location": {
        "line_number": 5,
        "start_index": 4,
        "end_index": 13
      }
    }
    ]
  },
  "error": {}
}
```

#### Failed
```http
HTTP/1.1 200 OK
Content-Type: application/json

{
  "job_id": "job-12345",
  "status": "failed",
  "results": {
    "findings": []
  },
  "error": "Failed to process job."
}
```

### Eligible stages

#### Scan job statuses

| Status | Meaning | Terminal state? |
|---|---|---|
| `pending` | The job has been created and is waiting to be processed. | false |
| `processing` | The Scanner Service is processing the submitted content. | false |
| `completed` | Scanning has finished successfully. | true |
| `failed` | Processing has reached a terminal failure. | true |

#### Scan Job status progression

| Status | Transition |
|---|---|
| `pending` | -> `processing` |
| `processing` | -> `completed` or `failed` |
| `completed` | -> `completed` (terminal) |
| `failed` | -> `failed` (terminal) |

