FROM golang:1.26-alpine AS builder

ARG SERVICE
ENV SERVICE=${SERVICE}

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/service ./cmd/${SERVICE}/main.go

# ---

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/service ./service

ENTRYPOINT ["./service", "--state", "prod"]
