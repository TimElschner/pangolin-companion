FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o pangolin-companion .

FROM alpine:3.21.3
RUN apk add --no-cache wget ca-certificates
WORKDIR /app
COPY --from=builder /app/pangolin-companion .
RUN mkdir /data
EXPOSE 8080/tcp
HEALTHCHECK --interval=30s --timeout=5s --retries=3 \
  CMD wget -qO- http://localhost:8080/healthz || exit 1
ENTRYPOINT ["/app/pangolin-companion"]
