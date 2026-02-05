# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /app
RUN apk add --no-cache ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /chainwatch ./cmd/chainwatch

# Runtime stage
FROM alpine:3.19
RUN apk add --no-cache ca-certificates
COPY --from=builder /chainwatch /chainwatch
EXPOSE 8080
USER nobody
ENTRYPOINT ["/chainwatch"]
CMD ["serve", "--config", "/config/config.yaml"]
