FROM golang:1.23-alpine AS builder

WORKDIR /app
COPY go.mod ./
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/server ./main.go

FROM alpine:3.20

RUN addgroup -S vyapar && adduser -S vyapar -G vyapar
WORKDIR /app
COPY --from=builder /app/server /app/server

USER vyapar
EXPOSE 8080
ENV BACKEND_PORT=8080

CMD ["/app/server"]
