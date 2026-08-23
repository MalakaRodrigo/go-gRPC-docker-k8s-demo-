# taskservice

A minimal gRPC service in Go, containerized and deployed to Kubernetes. Built to
practice the core pieces: proto definitions, unary + streaming RPCs, health
checks, graceful shutdown, and k8s probes/resources.

## Layout

- `proto/task.proto` — service and message definitions
- `gen/task/` — generated code (`make proto` to regenerate)
- `internal/server/` — RPC implementation (in-memory store)
- `cmd/server/` — server entrypoint
- `cmd/client/` — sample client exercising all three RPCs
- `Dockerfile` — multi-stage build, non-root, includes `grpc_health_probe`
- `k8s/` — Deployment (probes, resource limits) + ClusterIP Service

## Run locally

```
make run-server        # terminal 1
make run-client         # terminal 2
```

## Run in Kubernetes (kind)

```
make docker
make k8s-deploy
kubectl get pods -l app=taskservice
make k8s-delete
```

## What each RPC demonstrates

- `CreateTask` / `GetTask` — standard unary request/response
- `ListTasks` — server-side streaming
- `grpc.health.v1.Health` — what `livenessProbe`/`readinessProbe` in
  `k8s/deployment.yaml` actually calls via `grpc_health_probe`
- `SIGTERM` handling in `cmd/server/main.go` — `GracefulStop` so Kubernetes
  can roll pods without dropping in-flight requests
