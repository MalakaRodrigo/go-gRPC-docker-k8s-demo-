FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server

# grpc_health_probe is the standard way to give Kubernetes a gRPC-aware exec probe.
FROM alpine:3.20 AS health
ARG GRPC_HEALTH_PROBE_VERSION=v0.4.36
RUN apk add --no-cache curl && \
    curl -fsSL -o /bin/grpc_health_probe \
      https://github.com/grpc-ecosystem/grpc-health-probe/releases/download/${GRPC_HEALTH_PROBE_VERSION}/grpc_health_probe-linux-amd64 && \
    chmod +x /bin/grpc_health_probe

FROM alpine:3.20
RUN adduser -D -u 10001 appuser
COPY --from=build /out/server /usr/local/bin/server
COPY --from=health /bin/grpc_health_probe /usr/local/bin/grpc_health_probe
USER appuser
ENV PORT=50051
EXPOSE 50051
ENTRYPOINT ["/usr/local/bin/server"]
