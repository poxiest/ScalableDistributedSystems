FROM golang:1.23-alpine AS builder
RUN apk add --no-cache git

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /tmp/api-binary ./server/main.go
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /tmp/processor-binary ./processor/main.go

RUN ls -lh /tmp/api-binary /tmp/processor-binary

FROM alpine:latest

RUN apk add --no-cache ca-certificates wget

WORKDIR /app

COPY --from=builder /tmp/api-binary ./main
COPY --from=builder /tmp/processor-binary ./processor

RUN chmod +x ./main ./processor && \
    ls -lha /app/ && \
    echo "Binaries ready"

EXPOSE 8080

CMD ["./main"]