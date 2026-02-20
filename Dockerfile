FROM golang:1.24-alpine AS builder
WORKDIR /app
# Install CA certs here so we can copy them to the scratch image.
RUN apk add --no-cache ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o pangolin-companion .

FROM scratch
# CA certificates required for TLS calls to the Pangolin API.
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /app/pangolin-companion /app/pangolin-companion
EXPOSE 8080/tcp
HEALTHCHECK --interval=30s --timeout=5s --retries=3 \
  CMD ["/app/pangolin-companion", "--health-check"]
ENTRYPOINT ["/app/pangolin-companion"]
