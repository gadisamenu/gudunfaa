FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/worker ./cmd/worker \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ctl ./cmd/ctl \
 && mkdir -p /data/media

# The worker converts audio and takes backups, so it needs ffmpeg and the
# PostgreSQL client tools of the server's major version.
FROM alpine:3.22 AS worker
RUN apk add --no-cache ffmpeg postgresql17-client \
 && adduser -D -u 65532 nonroot
COPY --from=build /out/ /app/
COPY --from=build --chown=65532:65532 /data /data
USER nonroot
ENTRYPOINT []

FROM gcr.io/distroless/static-debian12:nonroot AS api
COPY --from=build /out/ /app/
COPY --from=build --chown=65532:65532 /data /data
EXPOSE 8080
ENTRYPOINT []
