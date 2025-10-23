FROM golang:1.25-alpine AS builder

WORKDIR /builder

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/

WORKDIR /builder/cmd/ddns/

RUN go build

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /builder/cmd/ddns/ddns /app

CMD ["./ddns"]
