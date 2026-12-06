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
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=backend-build /webcard /app/webcard
COPY migrations /app/migrations
ENV MIGRATIONS_DIR=/app/migrations
ENV WEB_DIST=/app/frontend/dist
COPY --from=frontend-build /src/frontend/dist /app/frontend/dist
EXPOSE 8080
ENTRYPOINT ["/app/webcard"]