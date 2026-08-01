# STAGE 1: Build Binary
FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /main cmd/api/main.go

# STAGE 2: Minimal Runtime Image
FROM alpine:3.21

RUN adduser -D -u 10001 appuser && \
    apk --no-cache add ca-certificates tzdata wget

WORKDIR /app
COPY --from=builder /main /app/main

USER appuser

EXPOSE 8080

CMD ["/app/main"]