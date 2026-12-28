# Stage 1: Build
FROM golang:1.27-alpine AS builder
WORKDIR /app
COPY main.go .
RUN CGO_ENABLED=0 GOOS=linux go build -o memos-fluxer-bridge main.go

# Stage 2: Run
FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/memos-fluxer-bridge .
EXPOSE 8080
CMD ["./memos-fluxer-bridge"]
