# Asynchronous Processing and Job Management

## 1. Submission Workflow

<!--
Document the complete workflow from the moment a client submits content
until the PII Service Interface returns a job identifier.

Include:
- Request validation.
- Fingerprint calculation.
- Find by fingerprint.
- Create job when no match exists.
- Queue publication.
- Response to the client.

Explain what happens when an existing job is found.
-->

## 2. Job Lifecycle

<!--
Document the supported job states:

- pending
- processing
- completed
- failed

Define:
- What each state means.
- Which component is responsible for each transition.
- The conditions required for a transition.
- Which transitions are invalid.

Include a state transition diagram.
-->

## 3. Queue Processing

<!--
Document how a Scanner receives and processes a queue message.

Include:
- Message contents.
- Job status updates.
- Content decoding.
- PII detection.
- Result persistence through Update job.
- Message acknowledgement.

Explain how the application handles duplicate message delivery.
-->

## 4. Retry and Failure Handling

<!--
Define a proposed retry policy.

Include:
- Retryable errors.
- Non-retryable errors.
- Maximum attempts.
- Backoff strategy.
- Dead-letter handling.
- Processing timeouts.
- Recovery of abandoned jobs.

Explain how sensitive information is protected during failure handling.
-->

## 5. Duplicate Submission Handling

<!--
Explain how the application prevents multiple jobs from being created
for identical content.

Include:
- Concurrent client submissions.
- Fingerprint lookup.
- Job creation conflicts.
- Reuse of an existing job_id.
- Deduplication scope and retention.

Explain why a lookup followed by an unconditional create is insufficient.
-->

## 6. Database and Queue Consistency

<!--
Explain the failure that can occur between creating a job and publishing
its queue message.

Compare possible approaches:
- Retrying publication.
- Scheduled recovery.
- Transactional outbox.

Select a proposed approach and justify the decision.
-->

## 7. Client Polling

<!--
Document how clients check job progress and retrieve results.

Include:
- The job identifier.
- The job retrieval operation.
- Expected status responses.
- Polling intervals.
- Client timeout behavior.
- Result retrieval.
- Job result retention.

Remember that Get job is the only operation that returns scan results.
-->

## 8. Open Questions

<!--
Record unresolved decisions that need to be addressed before implementation.
-->