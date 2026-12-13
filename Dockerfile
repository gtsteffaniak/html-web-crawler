FROM golang:1.24-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags='-w -s' -o /fetch ./cmd/fetch

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /fetch /usr/local/bin/fetch
ENTRYPOINT ["/usr/local/bin/fetch"]