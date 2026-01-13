# Multi-stage Dockerfile

# Stage 1: build the Go server
FROM golang:1.20-alpine AS builder

RUN apk add --no-cache git

WORKDIR /src

# Copy everything and build the server binary
COPY . .

# Build the server from the cmd/server package
RUN CGO_ENABLED=0 go build -ldflags='-s -w' -o /app/server ./cmd/server

# Stage 2: runtime image with git and jq so entrypoint can clone projects
FROM alpine:3.18

RUN apk add --no-cache git jq ca-certificates

WORKDIR /app

# Copy the built server from the builder stage
COPY --from=builder /app/server /app/server

# Copy the original config (entrypoint will create a runtime config from this)
COPY config/projects.json /app/config/projects.json.orig

# Copy entrypoint script that clones projects and starts the server
COPY scripts/entrypoint.sh /usr/local/bin/entrypoint.sh

RUN chmod +x /usr/local/bin/entrypoint.sh

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]

CMD []
