# Stage 1: Compile the Go binary
FROM golang:alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# CGO_ENABLED=0 ensures a static binary that doesn't rely on OS-level C libraries
RUN CGO_ENABLED=0 GOOS=linux go build -o mangafed .

# Stage 2: Run the binary in a tiny container
FROM alpine:latest
WORKDIR /root/
# Install CA certificates so the ActivityPub client can verify HTTPS signatures from other servers
RUN apk --no-cache add ca-certificates
COPY --from=builder /app/mangafed .
COPY db/migration ./db/migration

ENV PORT=8081
EXPOSE 8081

CMD ["./mangafed"]