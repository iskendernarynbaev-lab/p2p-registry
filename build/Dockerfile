FROM golang:1.25-alpine AS builder

WORKDIR /src

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go install -tags='no_clickhouse no_libsql no_mssql no_mysql no_sqlite3 no_vertica no_ydb' github.com/pressly/goose/v3/cmd/goose@latest
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/p2p-registry ./cmd/p2p-registry

FROM alpine:3.22

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /out/p2p-registry /app/p2p-registry
COPY --from=builder /go/bin/goose /usr/local/bin/goose
COPY configs /app/configs
COPY migrations /app/migrations

EXPOSE 8080

CMD ["/app/p2p-registry"]
