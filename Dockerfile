FROM golang:1.24.5 AS builder

ARG TARGETOS
ARG TARGETARCH
ARG CGO_ENABLED=0

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN mkdir -p bin

RUN GOOS=${TARGETOS} GOARCH=${TARGETARCH} CGO_ENABLED=${CGO_ENABLED} \
    go build -o bin/dsa-tools ./cmd/dsa-tools/main.go
