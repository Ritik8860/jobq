# jobq

> A distributed job queue written in Go, backed by PostgreSQL.

`jobq` is a job processing system where jobs are submitted through an HTTP API or CLI, persisted in PostgreSQL, and executed by independent workers.

Workers coordinate through PostgreSQL to claim and process jobs safely. If a worker crashes or loses its lease, the job can be recovered and retried by another worker.

No Redis. No Kafka. Just Go and PostgreSQL.

# Features

- HTTP API and CLI for job submission
- Persistent job storage
- Concurrent workers with atomic job claiming
- Lease-based worker ownership and heartbeats
- Fencing tokens to prevent stale workers from updating job state
- Retries with exponential backoff and jitter
- Dead-letter queue with job replay
- Idempotency keys for duplicate submissions
- Job priorities
- Configurable worker concurrency
- Graceful worker shutdown
- Prometheus metrics

# Architecture

```text
              HTTP API / CLI
                    |
                    v
               PostgreSQL
              /     |     \
             /      |      \
        Worker 1  Worker 2  Worker N
             \      |      /
              \     |     /
               Reaper Loop
```

PostgreSQL acts as the single source of truth for job state and worker coordination. Workers and the API communicate through the database rather than directly with each other.

# Delivery Guarantees

- At-least-once job execution
- Lease-based job recovery
- Stale worker protection through fencing tokens
- Idempotency support for duplicate submissions