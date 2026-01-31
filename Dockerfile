FROM golang:1.25-alpine AS builder
WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN go build -o slskd-ntfy . 

FROM alpine:latest
COPY --chown=65534:65534 --from=builder /app/slskd-ntfy .
USER 65534

EXPOSE 3210

ENTRYPOINT [ "./slskd-ntfy" ]
