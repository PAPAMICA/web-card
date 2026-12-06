# syntax=docker/dockerfile:1

FROM node:22-bookworm AS frontend-build
WORKDIR /src/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.26-bookworm AS backend-build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend-build /src/frontend/dist ./frontend/dist
RUN CGO_ENABLED=0 go build -o /webcard ./cmd/webcard

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl && rm -rf /var/lib/apt/lists/* \
  && useradd -r -u 10001 webcard \
  && mkdir -p /app/uploads /app/legacy-static \
  && chown -R webcard:webcard /app/uploads /app/legacy-static
WORKDIR /app
COPY --from=backend-build /webcard /app/webcard
COPY migrations /app/migrations
COPY legacy-static/README.md /app/legacy-static/README.md
ENV MIGRATIONS_DIR=/app/migrations
ENV WEB_DIST=/app/frontend/dist
ENV LEGACY_STATIC_ROOT=/app/legacy-static
COPY --from=frontend-build /src/frontend/dist /app/frontend/dist
USER webcard
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s CMD curl -fsS http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["/app/webcard"]