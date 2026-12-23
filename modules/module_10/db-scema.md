# DynamoDB Table Schema — DB Service

This document defines the Amazon DynamoDB table design that implements the data model, uniqueness guarantees, state transitions, and access patterns specified in [openapi.yaml](../module_9/openapi.yaml).

---

## 1. Design Overview

- **Table Name**: `pii-scan-jobs`
- **Design Pattern**: Single-table design with a dedicated fingerprint uniqueness/lookup item.
- **Billing Mode**: `PAY_PER_REQUEST` (On-Demand) to handle bursty scan workloads without manual capacity provisioning.
- **Encryption**: Server-side encryption enabled (AWS KMS).
- **Point-in-Time Recovery (PITR)**: Enabled.
- **Time to Live (TTL)**: Optional `expires_at` (Unix epoch seconds, `N`) attribute for automated record retention cleanup (must be kept aligned between a job item and its fingerprint lookup item).

### Why a Single-Table Design with a Fingerprint Lookup Item?

In DynamoDB, Global Secondary Indexes (GSIs) are **eventually consistent** and **cannot enforce uniqueness**. Using a dedicated `FINGERPRINT#<fingerprint>` item in the same table provides two major advantages:

1. **Atomic deduplication**: `POST /jobs` writes both the `JOB#<job_id>` item and the `FINGERPRINT#<fingerprint>` item in a single `TransactWriteItems` transaction with `attribute_not_exists(PK)`, preventing duplicate jobs under concurrent submissions.
2. **Strongly consistent O(1) lookup**: `GET /jobs?fingerprint=...` performs a strongly consistent `GetItem` directly on `FINGERPRINT#<fingerprint>` and reads only `job_id`, without scanning or maintaining a GSI.

---

## 2. Primary Key Schema

| Key Type | Attribute Name | DynamoDB Type | Description |
| --- | --- | --- | --- |
| Partition Key (HASH) | `PK` | `S` (String) | Entity-prefixed identifier (`JOB#<job_id>` or `FINGERPRINT#<fingerprint>`) |
| Sort Key (RANGE) | `SK` | `S` (String) | Fixed item subtype (`METADATA` or `LOOKUP`) |

### Entity Key Patterns

| Entity | `PK` | `SK` | Purpose |
| --- | --- | --- | --- |
| **Job Record** | `JOB#<job_id>` | `METADATA` | Stores full job state, scan results (when `completed`), and job error (when `failed`) |
| **Fingerprint Lookup** | `FINGERPRINT#<fingerprint>` | `LOOKUP` | Enforces `fingerprint` uniqueness and maps `fingerprint` -> `job_id` |

### Secondary Indexes

No Global Secondary Indexes (GSIs) or Local Secondary Indexes (LSIs) are required for the four DB Service OpenAPI operations; all four execute as single-item point operations or a two-item transaction against the base table.

*(Optional future extension: if background monitoring or stale-job recovery is added later, a sparse GSI with `GSI1PK = STATUS#<status>` and `GSI1SK = <updated_at>` can be added for `pending`/`running` jobs only.)*

---

## 3. Item Schemas and Attributes

### 3.1 Job Item (`PK = JOB#<job_id>`, `SK = METADATA`)

| Attribute | DynamoDB Type | Required | Maps to OpenAPI | Notes |
| --- | --- | --- | --- | --- |
| `PK` | `S` | Yes | — | `JOB#<job_id>` |
| `SK` | `S` | Yes | — | `METADATA` |
| `entity_type` | `S` | Yes | — | Constant `"JOB"` |
| `job_id` | `S` | Yes | `JobResponse.job_id` | Non-empty unique job identifier (e.g., ULID or UUID) |
| `fingerprint` | `S` | Yes | `CreateJobRequest.fingerprint` | Content fingerprint associated with this job |
| `status` | `S` | Yes | `JobStatus` | Enum: `pending`, `running`, `completed`, `failed` |
| `results` | `M` | Conditional | `ScanResults` | Present **only** when `status == "completed"`; omitted otherwise |
| `error` | `M` | Conditional | `JobError` | Present **only** when `status == "failed"`; omitted otherwise |
| `created_at` | `S` | Yes | — | Creation timestamp (RFC 3339 / ISO-8601 UTC) |
| `updated_at` | `S` | Yes | — | Last update timestamp (RFC 3339 / ISO-8601 UTC) |
| `expires_at` | `N` | No | — | Optional DynamoDB TTL (Unix epoch seconds) |

#### Nested Map: `results` (`ScanResults`)

| Attribute | DynamoDB Type | Required | Notes |
| --- | --- | --- | --- |
| `findings` | `L` (List of `M`) | Yes | Ordered list of `Finding` maps (may be empty `[]`) |

Each element in `results.findings` (`Finding`):

| Attribute | DynamoDB Type | Required | Notes |
| --- | --- | --- | --- |
| `type` | `S` | Yes | PII category (e.g., `EMAIL_ADDRESS`, `PHONE_NUMBER`). **Never store raw PII values.** |
| `location` | `M` | Yes | Location map (`line_number`: `N` >= 1, `start`: `N` >= 0, `end`: `N` > `start`) |

#### Nested Map: `error` (`JobError`)

| Attribute | DynamoDB Type | Required | Notes |
| --- | --- | --- | --- |
| `code` | `S` | Yes | Machine-readable job failure code (e.g., `SCAN_FAILED`) |
| `message` | `S` | Yes | Human-readable job failure explanation |

> **DynamoDB Reserved Words Note**: `status`, `error`, `type`, and `location` are DynamoDB reserved keywords. Always reference them via `ExpressionAttributeNames` (for example, `#status`, `#error`) in projection, update, and condition expressions.

---

### 3.2 Fingerprint Lookup Item (`PK = FINGERPRINT#<fingerprint>`, `SK = LOOKUP`)

| Attribute | DynamoDB Type | Required | Maps to OpenAPI | Notes |
| --- | --- | --- | --- | --- |
| `PK` | `S` | Yes | — | `FINGERPRINT#<fingerprint>` |
| `SK` | `S` | Yes | — | `LOOKUP` |
| `entity_type` | `S` | Yes | — | Constant `"FINGERPRINT"` |
| `fingerprint` | `S` | Yes | `CreateJobRequest.fingerprint` | Unique content fingerprint |
| `job_id` | `S` | Yes | `JobIdResponse.job_id` | Identifier of the owning job record |
| `created_at` | `S` | Yes | — | Creation timestamp (RFC 3339 / ISO-8601 UTC) |
| `expires_at` | `N` | No | — | Optional DynamoDB TTL matching the owning job item |

---

## 4. Access Pattern Mapping to OpenAPI Operations

| OpenAPI Operation | DynamoDB Operation | Key / Parameters | Consistency & Conditions | HTTP / Error Mapping |
| --- | --- | --- | --- | --- |
| **`POST /jobs`** (`createJob`) | 1. `TransactWriteItems` (2 `Put`s)<br>2. On `ConditionalCheckFailed`: `GetItem` | Put `JOB#<new_id>`/`METADATA` and `FINGERPRINT#<fp>`/`LOOKUP` | Both `Put`s require `attribute_not_exists(PK)`. Follow-up `GetItem` uses `ConsistentRead: true`. | Success -> `201 Created`<br>Existing fingerprint -> `200 OK`<br>Unresolvable conflict -> `409 Conflict` (`JOB_CONFLICT`)<br>DB failure -> `500` (`INTERNAL_ERROR`) |
| **`GET /jobs?fingerprint=...`** (`findJobByFingerprint`) | `GetItem` | `PK = FINGERPRINT#<fp>`, `SK = LOOKUP` | `ConsistentRead: true`, `ProjectionExpression: "job_id"` | Found -> `200 OK` (`JobIdResponse`)<br>Not found -> `204 No Content`<br>DB failure -> `500` (`INTERNAL_ERROR`) |
| **`GET /jobs/{job_id}`** (`getJob`) | `GetItem` | `PK = JOB#<job_id>`, `SK = METADATA` | `ConsistentRead: true`, `ProjectionExpression: "job_id, #status, results, #error"` | Found -> `200 OK` (`JobResponse`)<br>Not found -> `404 Not Found` (`JOB_NOT_FOUND`)<br>DB failure -> `500` (`INTERNAL_ERROR`) |
| **`PATCH /jobs/{job_id}`** (`updateJob`) | `UpdateItem` | `PK = JOB#<job_id>`, `SK = METADATA` | `ConditionExpression` enforces existence and valid prior status; `ReturnValuesOnConditionCheckFailure: ALL_OLD` | Success -> `204 No Content`<br>No old item -> `404 Not Found` (`JOB_NOT_FOUND`)<br>Invalid transition/state conflict -> `400` (`INVALID_INPUT`) or `409` (`JOB_CONFLICT`)<br>DB failure -> `500` (`INTERNAL_ERROR`) |

---

## 5. Atomic State Transitions (`PATCH /jobs/{job_id}`)

Application validation first verifies that the request body satisfies the status/field invariants (`results` required and `error` absent for `completed`; `error` required and `results` absent for `failed`; both absent for `running`), returning `400 Bad Request` (`INVALID_INPUT`) otherwise.

DynamoDB then enforces the state machine atomically via `ConditionExpression`:

| Target Status | `ConditionExpression` | `UpdateExpression` |
| --- | --- | --- |
| `running` | `attribute_exists(PK) AND #status = :pending` | `SET #status = :running, updated_at = :now` |
| `completed` | `attribute_exists(PK) AND #status = :running` | `SET #status = :completed, results = :results, updated_at = :now REMOVE #error` |
| `failed` | `attribute_exists(PK) AND #status = :running` | `SET #status = :failed, #error = :error, updated_at = :now REMOVE results` |

Because `ReturnValuesOnConditionCheckFailure: ALL_OLD` is set on `UpdateItem`, a `ConditionalCheckFailedException` immediately reveals whether the job does not exist (`404 JOB_NOT_FOUND`) or exists in an incompatible state (`409 JOB_CONFLICT` / `400 INVALID_INPUT`) without an extra read.

---

## 6. Example Items

### Fingerprint Lookup Item

```json
{
  "PK": "FINGERPRINT#sha256:9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
  "SK": "LOOKUP",
  "entity_type": "FINGERPRINT",
  "fingerprint": "sha256:9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
  "job_id": "job_01J9X4K8M2N7Q5R3T6V9W1Y2Z3",
  "created_at": "2026-12-22T16:30:00Z"
}
```

### Job Item — `pending`

```json
{
  "PK": "JOB#job_01J9X4K8M2N7Q5R3T6V9W1Y2Z3",
  "SK": "METADATA",
  "entity_type": "JOB",
  "job_id": "job_01J9X4K8M2N7Q5R3T6V9W1Y2Z3",
  "fingerprint": "sha256:9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
  "status": "pending",
  "created_at": "2026-12-22T16:30:00Z",
  "updated_at": "2026-12-22T16:30:00Z"
}
```

### Job Item — `completed`

```json
{
  "PK": "JOB#job_01J9X4K8M2N7Q5R3T6V9W1Y2Z3",
  "SK": "METADATA",
  "entity_type": "JOB",
  "job_id": "job_01J9X4K8M2N7Q5R3T6V9W1Y2Z3",
  "fingerprint": "sha256:9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
  "status": "completed",
  "results": {
    "findings": [
      {
        "type": "EMAIL_ADDRESS",
        "location": {
          "line_number": 1,
          "start": 14,
          "end": 31
        }
      }
    ]
  },
  "created_at": "2026-12-22T16:30:00Z",
  "updated_at": "2026-12-22T16:30:05Z"
}
```

### Job Item — `failed`

```json
{
  "PK": "JOB#job_01J9X4K8M2N7Q5R3T6V9W1Y2Z4",
  "SK": "METADATA",
  "entity_type": "JOB",
  "job_id": "job_01J9X4K8M2N7Q5R3T6V9W1Y2Z4",
  "fingerprint": "sha256:4b227777d4dd1fc61c6f884f48641d02b4d121d3fd328cb08b5531fcacdabf8a",
  "status": "failed",
  "error": {
    "code": "SCAN_FAILED",
    "message": "Submitted content could not be decoded."
  },
  "created_at": "2026-12-22T16:31:00Z",
  "updated_at": "2026-12-22T16:31:02Z"
}
```

---

## 7. Table Provisioning Reference (AWS CLI)

```bash
aws dynamodb create-table \
  --table-name pii-scan-jobs \
  --attribute-definitions \
    AttributeName=PK,AttributeType=S \
    AttributeName=SK,AttributeType=S \
  --key-schema \
    AttributeName=PK,KeyType=HASH \
    AttributeName=SK,KeyType=RANGE \
  --billing-mode PAY_PER_REQUEST \
  --sse-specification Enabled=true
```

---

## 8. Constraints and Operational Notes

- **Item size limit**: DynamoDB limits items to 400 KB. Because raw submitted text and detected PII values are never stored (only finding types, line numbers, and integer offsets), typical job items remain well under a few kilobytes. If documents could ever yield tens of thousands of findings, findings should be offloaded to S3 with a pointer stored on the job item.
- **No raw PII at rest**: Neither the submitted content nor detected PII strings are persisted in `pii-scan-jobs`.
- **Operation errors vs. job errors**: Only `JobError` (`error` map on `failed` jobs) is stored in DynamoDB. API-level `ErrorResponse` payloads (`INVALID_INPUT`, `JOB_NOT_FOUND`, `JOB_CONFLICT`, `AUTH_FAILED`, `INTERNAL_ERROR`) are generated dynamically by the DB Service in response to request validation, auth checks, or DynamoDB errors.
