# ====== Build stage ======
FROM golang:1.24.5 AS builder
WORKDIR /app

ENV GOTOOLCHAIN=auto

# Cache deps
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build statically linked binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/booking ./cmd/server

# ====== Runtime stage ======
FROM gcr.io/distroless/base-debian12
WORKDIR /app

COPY --from=builder /app/booking /app/booking
COPY config/ /app/config/

USER 65532:65532
EXPOSE 8080
ENV APP_ENV=prod
ENTRYPOINT ["/app/booking"]

