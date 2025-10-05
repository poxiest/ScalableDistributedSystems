FROM golang:1.23-alpine AS builder
RUN apk add --no-cache git

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o main server/main.go

FROM alpine:latest

RUN apk add --no-cache ca-certificates

WORKDIR /src
COPY --from=builder /src/main .

EXPOSE 8080

ENTRYPOINT ["./main"]