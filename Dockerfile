# syntax=docker/dockerfile:1

FROM oven/bun:1 AS frontend
WORKDIR /app
COPY package.json ./
RUN bun install
COPY . .
RUN bun run build

FROM golang:1.27-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /app/public/build ./public/build
RUN CGO_ENABLED=0 go build -trimpath -o /out/aksara-app .

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S app -G app
WORKDIR /app
COPY --from=build /out/aksara-app /usr/local/bin/aksara-app
COPY --from=build /src/public ./public
RUN mkdir -p storage/framework/cache storage/framework/sessions storage/framework/views storage/logs \
    && chown -R app:app /app
USER app
EXPOSE 8000
HEALTHCHECK --interval=10s --timeout=3s --retries=5 --start-period=10s \
    CMD wget -qO- http://127.0.0.1:8000/up || exit 1
ENTRYPOINT ["aksara-app"]
