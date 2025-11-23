#multistage сборка
# build
FROM golang:1.24.2-alpine AS builder
WORKDIR /pr-reviewer-service
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o pr-reviewer-service ./cmd

#finale image
FROM alpine:3.18
RUN apk add --no-cache ca-certificates
WORKDIR /pr-reviewer-service
COPY --from=builder /pr-reviewer-service/pr-reviewer-service .
COPY --from=builder /pr-reviewer-service/migrations ./migrations
EXPOSE 8080
CMD ["./pr-reviewer-service"]