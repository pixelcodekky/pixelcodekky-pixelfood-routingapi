#Stage 1: Build the Go application
FROM golang:1.24-alpine AS builder

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Copy the .env file (important if your app uses it during build or run)
COPY .env .env

RUN go build -o main .

#stage 2: Create the final image
FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/main .
COPY --from=builder /app/.env .

EXPOSE 5600

CMD ["./main"]


