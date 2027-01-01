# Stage 1: Builder
FROM golang:1.27.4-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o main main.go

# Stage 2: Final Image
FROM alpine
WORKDIR /app
COPY --from=builder /app/main .
COPY --from=migrate/migrate /usr/local/bin/migrate .
COPY app.env .
COPY start.sh .
COPY wait-for.sh .
COPY db/migrations ./migrations

EXPOSE 8080
CMD ["/app/main"]
ENTRYPOINT ["/app/start.sh"]
