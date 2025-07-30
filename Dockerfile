FROM golang:1.24.5 AS builder

ARG TARGETOS
ARG TARGETARCH
ARG CGO_ENABLED=0

ENV GOOS=${TARGETOS} \
    GOARCH=${TARGETARCH} \
    CGO_ENABLED=${CGO_ENABLED}

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .

RUN mkdir -p bin && \
    go build -ldflags="-s -w" -o bin/dsa-tools ./cmd/dsa-tools/main.go
