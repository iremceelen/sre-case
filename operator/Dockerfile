FROM golang:1.26 AS builder

WORKDIR /app

COPY . .

RUN go mod tidy
RUN go build -o health-controller .

FROM debian:bookworm-slim

WORKDIR /

COPY --from=builder /app/health-controller .

CMD ["./health-controller"]