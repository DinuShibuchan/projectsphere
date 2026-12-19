FROM golang:1.26-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/projectsphere-api ./cmd/api

FROM alpine:3.21
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /app/bin/projectsphere-api /app/projectsphere-api
RUN mkdir -p /app/uploads

EXPOSE 8080
ENTRYPOINT ["/app/projectsphere-api"]
