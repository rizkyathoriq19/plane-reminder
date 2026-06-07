FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o plane-discord-reminder ./cmd/reminder

FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /opt/plane-discord-reminder
COPY --from=builder /app/plane-discord-reminder .
ENTRYPOINT ["./plane-discord-reminder"]
