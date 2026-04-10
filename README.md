# AP2 Assignment 1
## Clean Architecture-Based Microservices

## 1) Project Overview

This project is a two-service medical scheduling platform in Go:

- `Doctor Service` manages doctors.
- `Appointment Service` manages appointments.
- Services communicate only through REST.

## 2) Services

### Doctor Service (`http://localhost:8081`)

Endpoints:
- `POST /doctors`
- `GET /doctors/:id`
- `GET /doctors`

Rules:
- `full_name` is required
- `email` is required
- `email` must be unique

### Appointment Service (`http://localhost:8082`)

Endpoints:
- `POST /appointments`
- `GET /appointments/:id`
- `GET /appointments`
- `PATCH /appointments/:id/status`

Rules:
- `title` is required
- `doctor_id` is required
- referenced doctor must exist in Doctor Service
- `status` must be `new`, `in_progress`, or `done`
- transition `done -> new` is not allowed

## 3) Architecture

Each service follows Clean Architecture:

- `model`
- `usecase`
- `repository`
- `transport/http`
- `app`

Dependency flow:

`transport -> usecase -> interfaces <- repository/client`

Business logic is implemented in `usecase`.

## 4) Project Structure

```text
.
├── cmd
│   ├── doctor
│   └── appointment
├── internal
│   ├── doctor
│   │   ├── app
│   │   ├── model
│   │   ├── repository
│   │   ├── transport/http
│   │   └── usecase
│   └── appointment
│       ├── app
│       ├── client
│       ├── model
│       ├── repository
│       ├── transport/http
│       └── usecase
├── api_examples.http
├── go.mod
├── go.sum
├── main.go
└── README.md
```

## 5) Inter-Service Communication

`Appointment Service` calls:

- `GET /doctors/:id`

Result handling:

- `200` -> doctor exists
- `404` -> doctor does not exist
- timeout/network error -> doctor service unavailable

## 6) Failure Scenario

If Doctor Service is unavailable:

- appointment create/update is rejected
- response: `503 Service Unavailable`
- error is logged inside Appointment Service

Current resilience:

- outbound HTTP timeout is set to `2s`

## 7) Why No Shared Database

Each service owns its data and repository implementation.
This keeps boundaries clear and avoids tight coupling.

## 8) Run

Run both services with one command:

```bash
go mod tidy
go run .
```

Optional separate run:

```bash
go run ./cmd/doctor
```

```bash
go run ./cmd/appointment
```

## 9) Quick Defense Notes

- Thin handlers, business logic in `usecase`
- Interface-based dependencies
- REST-only boundary between services
- Failure handling: stop Doctor Service, call `POST /appointments`, get `503`
