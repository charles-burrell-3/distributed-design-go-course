# Data Persistence and Duplicate Detection

## 1. Job Data Model

<!--
Define the logical structure of a job record.

Include:
- job_id
- fingerprint
- status
- created_at
- updated_at
- results
- error

Explain why the original submitted text and Base64 content are not stored.

Both results and error must be part of the logical job record.
-->

## 2. Scan Results Model

<!--
Define the structure of the results object.

Include:
- findings collection
- finding type
- location information

Detected PII values must never be included in scan results.

Explain whether results should be embedded in the job record or stored
separately with a reference from the job record. Justify your choice.

The logical job record must always expose results.findings as a list.
-->

## 3. Polling Response

<!--
Document the response returned by Get job.

The response must always contain:
- job_id
- status
- results
- error

The results object must always contain a findings list.
The error object must always be present.

Document the representation used when findings or errors are absent.

Ensure that no detected PII values are exposed.
-->

## 4. Fingerprint Generation

<!--
Describe how the PIISI generates a fingerprint.

Evaluate:
- Conventional cryptographic hashing.
- Keyed hashing such as HMAC.
- Privacy risks.
- Key management requirements.
-->

## 5. Content Normalization

<!--
Define whether content normalization is required before fingerprinting.

Consider:
- Case sensitivity.
- Whitespace.
- Line endings.
- Unicode normalization.
- Character encoding.

Explain the consequences of the chosen rules.
-->

## 6. Duplicate Detection

<!--
Document how Find by fingerprint works.

It must return only:
- The matching job_id; or
- An indication that no match exists.

Explain how the database prevents concurrent duplicate creation.

Document the deduplication scope and retention period.
-->

## 7. DB Service Contract

<!--
Document the following operations:

- Create job
- Find by fingerprint
- Get job
- Update job

Update job must accept:
- Required job_id.
- Required new status.
- Optional error.
- Optional results.

There must not be a separate Store results operation.

Ensure that scan results contain no detected PII values.
-->

## 8. Retention and Deletion

<!--
Define proposed retention requirements for:
- Job records.
- Scan results.
- Fingerprints.
- Error information.
- Temporary processing content.

Explain how deletion and retention interact.
-->

## 9. Open Questions

<!--
Record unresolved decisions that must be addressed before implementation.
-->