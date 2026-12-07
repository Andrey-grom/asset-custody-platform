# syntax=docker/dockerfile:1

FROM golang:1.27.4-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/custody ./cmd/custody

FROM alpine:3.22

RUN apk add --no-cache ca-certificates wget \
    && adduser -D -H -u 65532 app

COPY --from=build /out/custody /usr/local/bin/custody

USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/custody"]
