# Build stage
FROM golang:1.25 AS builder

WORKDIR /app

# Install gcc for sqlite3 
RUN apt-get update && apt-get install -y gcc

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o forum cmd/server/main.go

# Runtime stage
FROM debian:bookworm-slim

WORKDIR /app

COPY --from=builder /app/forum .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static
RUN mkdir -p static/uploads

EXPOSE 8080

CMD ["./forum"]