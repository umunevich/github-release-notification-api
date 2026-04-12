# GitHub Release Notification API

A monolithic service that allows users to subscribe to email notifications about new GitHub repository releases.


## Features

- Subscribe to GitHub repositories (`owner/repo`)
- Email confirmation flow
- Unsubscribe via token
- View active subscriptions by email
- Background scanner for new releases
- Email notifications on new releases
- Database-backed persistence
- Dockerized deployment


## API Endpoints

| Method | Endpoint | Description |
|--------|--------|-------------|
| POST | `/api/subscribe` | Subscribe to repository notifications |
| GET | `/api/confirm/{token}` | Confirm subscription |
| GET | `/api/unsubscribe/{token}` | Unsubscribe |
| GET | `/api/subscriptions?email=` | Get subscriptions by email |


## How it works

1. User submits email + repository (`owner/repo`)
2. Service validates repository via GitHub API
3. Subscription is created in DB (unconfirmed)
4. Confirmation email is sent with token
5. User confirms subscription via `/confirm/{token}`
6. Background scanner periodically:
   - checks latest GitHub releases
   - compares with `last_seen_tag`
   - sends emails for new releases

## Architecture

This is a single monolithic service consisting of:

- HTTP API (Chi router) (+ability to add any other type of server)
- Background scanner (release polling worker)
- Email notifier (SMTP)
- PostgreSQL storage

## Running the project

### Start with Docker

```bash
docker compose up --build
```

## Developer Notes / Design Trade-offs

Unfortunately, I did not have enough time to fully refine all architectural decisions or introduce more advanced patterns (such as event-driven design, message queues, or distributed job processing).

However, I made a conscious effort to:

1. Separate business logic (use cases) from infrastructure details (HTTP, DB, SMTP, GitHub API)
2. Keep the system modular and testable
3. Isolate external dependencies behind interfaces
4. Ensure core logic remains independent of frameworks
5. Implement a background scanner as part of the same monolith

### Trade-offs

Some simplifications were intentionally made:

1. Scanner runs in a single instance (no distributed locking)
2. No retry queue for failed email deliveries
3. No caching layer for GitHub API requests
4. Simple error handling instead of complex retry strategies
5. Minimal observability (no metrics/tracing)

These decisions were made to keep the implementation focused, readable, and aligned with the task scope.

### What next I would improve with more time

Introduce observability (Prometheus + tracing)
Improve test coverage with integration tests and test containers
