# AP2 Assignment 2
## gRPC Migration of Medical Scheduling Platform

## Project Overview

This repository contains two microservices migrated from REST to gRPC:

- `Doctor Service` owns doctor data and validation rules.
- `Appointment Service` owns appointment data and status transitions.
- All client-to-service and inter-service communication is gRPC.

Business logic and Clean Architecture boundaries from Assignment 1 are preserved.

## Architecture and Responsibilities

Each service keeps the same dependency direction:

`transport/grpc -> usecase -> interfaces <- repository/client`

- `model`: domain entities and rules.
- `usecase`: business rules.
- `repository`: in-memory data storage.
- `transport/grpc`: thin gRPC delivery layer with proto-domain mapping.
- `app`/`cmd`: wiring, dependency injection, and gRPC server startup.

Service ownership:

- `doctor-service` owns `Doctor`.
- `appointment-service` owns `Appointment`.

## gRPC Ports and Flow

- `doctor-service`: `localhost:50051`
- `appointment-service`: `localhost:50052`

Communication flow:

1. Client calls `AppointmentService` RPC.
2. Appointment use case validates input.
3. Appointment service calls `DoctorService.GetDoctor` via injected gRPC client.
4. On successful doctor validation, appointment use case proceeds.
5. Errors are mapped to standard gRPC status codes.

## Architecture Diagram

```mermaid
flowchart LR
    C[Client / grpcurl] --> A[Appointment Service :50052]
    A -->|GetDoctor (gRPC)| D[Doctor Service :50051]
    A --> AR[(Appointment Repository)]
    D --> DR[(Doctor Repository)]
```

## Proto Contracts

Proto files:

- `doctor-service/proto/doctor.proto`
- `appointment-service/proto/appointment.proto`

Generated stubs (committed):

- `doctor-service/proto/doctor.pb.go`
- `doctor-service/proto/doctor_grpc.pb.go`
- `appointment-service/proto/appointment.pb.go`
- `appointment-service/proto/appointment_grpc.pb.go`

### Doctor Service RPCs

- `CreateDoctor(CreateDoctorRequest) returns (DoctorResponse)`
- `GetDoctor(GetDoctorRequest) returns (DoctorResponse)`
- `ListDoctors(ListDoctorsRequest) returns (ListDoctorsResponse)`

Rules:

- `full_name` required.
- `email` required.
- `email` must be unique.

### Appointment Service RPCs

- `CreateAppointment(CreateAppointmentRequest) returns (AppointmentResponse)`
- `GetAppointment(GetAppointmentRequest) returns (AppointmentResponse)`
- `ListAppointments(ListAppointmentsRequest) returns (ListAppointmentsResponse)`
- `UpdateAppointmentStatus(UpdateStatusRequest) returns (AppointmentResponse)`

Rules:

- `title` required.
- `doctor_id` required.
- doctor must exist (remote gRPC check).
- status must be `new`/`in_progress`/`done`.
- `done -> new` transition is forbidden.

## Error Handling Strategy

gRPC status code mapping:

- missing required fields -> `InvalidArgument`
- duplicate email -> `AlreadyExists`
- doctor not found in doctor service -> `NotFound` (Doctor Service)
- doctor not found during appointment validation -> `FailedPrecondition`
- doctor service unavailable/timeouts/network failures -> `Unavailable`
- invalid status or forbidden transition -> `InvalidArgument`
- appointment not found -> `NotFound`

## Failure Scenario

If `doctor-service` is down, `appointment-service` cannot validate doctor references:

- create/update appointment calls fail;
- appointment handler returns `codes.Unavailable`;
- message: `cannot validate doctor: doctor service is unavailable`.

Production extensions (not implemented in this assignment): retries, circuit breaker, and richer timeout policies.

## REST vs gRPC Trade-offs

1. **Performance/serialization:** gRPC uses protobuf (binary, compact, faster than JSON in most cases).
2. **Contract safety:** `.proto` gives strict, versionable contracts and generated typed clients.
3. **Developer ergonomics:** REST is easier to inspect manually; gRPC needs dedicated tools (`grpcurl`, Postman gRPC).
4. **Streaming support:** gRPC natively supports streaming RPCs; REST typically requires extra patterns.

Use REST for public/simple browser-facing APIs; use gRPC for internal microservice-to-microservice typed communication.

## How To Regenerate Proto Stubs

Install tools:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

Generate:

```bash
export PATH="$PATH:$HOME/go/bin"
protoc --proto_path=. --go_out=. --go-grpc_out=. \
  doctor-service/proto/doctor.proto \
  appointment-service/proto/appointment.proto
```

## Run Locally

Start each service in separate terminals:

```bash
cd doctor-service
go run .
```

```bash
cd appointment-service
go run .
```

Optional env vars:

- `DOCTOR_SERVICE_ADDR` (default: `localhost:50051`) for appointment service upstream target.

## Testing Artifact

See `api_examples.http` for grpcurl command list covering all required RPCs and error scenarios.
