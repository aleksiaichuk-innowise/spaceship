FROM golang:1.26-bookworm AS builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags='-w -s' \
    -o /build/bin/api \
    ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=builder /build/bin/api .

# distroless/static-debian12:nonroot already runs as uid 65532 (nonroot),
# no separate user/group setup needed.

EXPOSE 8080

ENTRYPOINT ["./api"]