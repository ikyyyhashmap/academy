# Multi-stage build for Unified CS, Networking & Cybersecurity Academy

FROM docker.io/library/node:22-alpine AS web-builder
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM docker.io/library/golang:alpine AS go-builder
WORKDIR /src
ENV GOTOOLCHAIN=auto
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY db/ ./db/
RUN go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM docker.io/library/alpine:3.21
RUN apk add --no-cache ca-certificates tzdata git \
  && adduser -D -H -u 10001 academy
WORKDIR /app
COPY --from=go-builder /out/server /app/server
COPY --from=web-builder /src/web/dist /app/web/dist
COPY testdata/content /app/content

ENV LISTEN_ADDR=:8085 \
    WEB_DIST_DIR=/app/web/dist \
    CONTENT_DIR=/app/content \
    AUTO_MIGRATE=true

EXPOSE 8085
USER academy
ENTRYPOINT ["/app/server"]
CMD ["serve"]
