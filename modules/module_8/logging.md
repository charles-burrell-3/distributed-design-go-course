# Logging and Operational Considerations

## 1. Logging Strategy

<!--
Describe the logging approach used by the application.

Explain:
- Which events each component logs.
- Which structured fields are included.
- How log severity is assigned.
- How sensitive information is excluded.
-->

## 2. Correlation and Distributed Tracing

<!--
Explain how related operations are connected across components.

Address:
- Request IDs.
- Job IDs.
- Correlation IDs.
- Trace IDs.
- Propagation of correlation and trace context through the queue.
-->

## 3. Metrics and Dashboards

<!--
Identify the metrics collected by each component.

Explain:
- What each metric measures.
- What operational problem it helps identify.
- Which metrics should appear on the main dashboard.
-->

## 4. Health Checks

<!--
Define the health checks required for:
- PIISI.
- DB Service.
- Scanner.

Distinguish liveness, readiness, and dependency health.
-->

## 5. Failure Handling and Recovery

<!--
Describe how the application responds to the failure scenarios
identified in this lesson.

Address retries, backoff, dead-letter handling, abandoned jobs,
queue backlogs, and graceful shutdown.
-->

## 6. Alerts and Operational Response

<!--
Define the alerts required by the application.

For each alert, identify:
- Trigger condition.
- Severity.
- Responsible component.
- Expected operational response.
-->

## 7. Log Retention and Access Control

<!--
Describe log retention, access permissions, protection,
and auditing requirements.

Explain how these policies prevent operational logs from
becoming a source of sensitive information exposure.
-->

## 8. Outstanding Design Decisions

<!--
List any decisions that still require further investigation
or agreement.

Do not select specific cloud services or vendors in this exercise.
-->