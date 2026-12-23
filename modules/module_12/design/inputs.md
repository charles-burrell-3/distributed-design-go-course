# PIISI Inputs

## Request Headers

| Header | Purpose | Example |
|---|---|---|
| `X-API-KEY` | Supplies the API key used to authenticate the client. | `x0a2x8b1c3d9f7g5h2j4k6m8n0p2q4r6s8` |
| `Accept` | Indicates the response format expected by the client. | `application/json` |
| `Content-Type` | Indicates the format of the submitted request body. | `application/json` |

## Operations


| Operation | Purpose | Client input |
|---|---|---|
| Submit content | Requests that submitted content be scanned for PII. | Base64-encoded content. |
| Retrieve job | Retrieves the current status and results of a previously submitted job. | Job identifier. |

### Submit Content

#### Request Body

*HTTP Method*: POST

| Field | Type | Required | Description |
|---|---|---|---|
| `content` | string | Yes | Base64-encoded text to be scanned. |

#### Example Request Body

```json
{
    "content": "dGVzdA=="
}
```


### Retrieve Job

#### Request Parameters
*HTTP Method*: GET

| Field | Type | Required | Description |
|---|---|---|---|
| `job_id` | string | Yes | Identifies the job to retrieve. |

### Example HTTP Request

```http
GET /jobs/dGVzdA== HTTP/1.1
Host: api.example.com
X-API-KEY: x0a2x8b1c3d9f7g5h2j4k6m8n0p2q4r6s8
Accept: application/json

```