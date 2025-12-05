# builder stage: build binary and generate swagger docs
FROM golang:1.24-alpine AS builder
WORKDIR /src

RUN apk add --no-cache git ca-certificates bash

ENV GOPATH=/go
ENV PATH=$PATH:/go/bin

COPY go.mod go.sum ./
RUN go mod download

# install swag generator inside builder
RUN go install github.com/swaggo/swag/cmd/swag@latest

COPY . .

# generate swagger docs inside builder image
RUN swag init -g ./cmd/receipto/main.go -o ./docs

# build binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /receipto ./cmd/receipto

# final stage
FROM alpine:3.18
RUN apk add --no-cache ca-certificates

WORKDIR /app

# copy binary and generated docs
COPY --from=builder /receipto /app/receipto
COPY --from=builder /src/docs /app/docs

EXPOSE 8080

ENTRYPOINT ["./receipto"]