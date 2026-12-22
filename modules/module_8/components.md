# Component Responsibilities and Communication

## 1. PII Service Interface

<!--
Document the responsibilities of the PII Service Interface.

Include:
- Client-facing operations.
- Request validation and authentication.
- Job creation and coordination.
- Message queue publishing.
- Job status and result retrieval.

Identify responsibilities that explicitly do not belong to this component.
-->

## 2. DB Service

<!--
Document the responsibilities of the DB Service.

Include:
- Job persistence.
- Job status updates.
- Scan result persistence and retrieval.
- Duplicate-content lookup.
- Database access boundaries.

Explain why other components must not access the database directly.
-->

## 3. Scanner

<!--
Document the responsibilities of the Scanner.

Include:
- Queue message consumption.
- Content decoding.
- PII detection across all supported categories.
- Result reporting.
- Job status updates.

Explain why detection must not be restricted by the country in which
the application operates.

Identify responsibilities that explicitly do not belong to this component.
-->

## 4. Communication Contracts

<!--
For each component interaction, document:

- Source component.
- Destination component.
- Communication method.
- Operation or message purpose.
- Required input.
- Expected output or outcome.
- Possible errors.

For DB Service operations, distinguish between:
- Find by fingerprint, which returns only a job_id when found.
- Get job, which returns job details, status, and results.
- Update job, which accepts a new status and optional error information
  and scan results.

For the queue message, document why country codes are not required.
-->

## 5. Data Ownership

<!--
Identify which component owns each category of information.

Include:
- Job records.
- Scan results.
- Content fingerprints.
- Submitted content during processing.
-->

## 6. Architectural Trade-offs

<!--
Describe the advantages and disadvantages of the proposed component separation.

Identify at least two risks introduced by distributed communication and explain
how the design could address them.
-->

## 7. Open Questions

<!--
Record unresolved decisions that need to be addressed before implementation.
-->