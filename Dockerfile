# Multi-stage build: compile every cmd/ binary once, ship them in one tiny image.
# Each application container runs the same image with a different `command:`.
FROM golang:1.25 AS build
WORKDIR /src

# Cache module downloads separately from source changes.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# Static binaries (CGO off) so they run in a distroless/static runtime.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/ ./cmd/...

# Distroless static: no shell, minimal attack surface, includes CA certs so the
# push-worker can make outbound HTTPS calls to Web Push endpoints.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ /usr/local/bin/
# Default command is overridden per service in docker-compose.
ENTRYPOINT []
