# syntax=docker/dockerfile:1.6

########################
# Build stage
########################
FROM golang:1.22-alpine AS build
RUN apk add --no-cache build-base git

# Auto-upgrade toolchain if go.mod requires newer Go
ENV GOTOOLCHAIN=auto
ENV CGO_ENABLED=1

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build \
    go build -o /out/app .

########################
# Runtime stage
########################
FROM alpine:3.20
RUN adduser -D -H -u 10001 app && mkdir -p /data
WORKDIR /app

# Binary + static web
COPY --from=build /out/app /app/app
COPY web/ /app/web/

RUN chown -R app:app /app /data
USER app

EXPOSE 3000
ENV DB_DSN="file:/data/app.db?cache=shared&_busy_timeout=10000"

CMD ["/app/app"]
