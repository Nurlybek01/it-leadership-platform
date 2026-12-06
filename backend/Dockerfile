# syntax=docker/dockerfile:1
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/backend ./cmd/server

FROM alpine:3.21
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 app
WORKDIR /app
COPY --from=build /out/backend /app/backend
RUN mkdir -p /data/uploads && chown app /data/uploads
ENV UPLOAD_DIR=/data/uploads
VOLUME /data/uploads
USER app
EXPOSE 8080
ENTRYPOINT ["/app/backend"]
