FROM golang:1.26-alpine AS build
WORKDIR /src
COPY services/common ./common
WORKDIR /src/reservations
COPY services/reservations/go.mod services/reservations/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY services/reservations/ ./
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

FROM alpine:3.22
RUN adduser -D -H app && mkdir /data && chown app /data
USER app
COPY --from=build /out/app /app
ENV PORT=8080 DB_PATH=/data/reservations.db
EXPOSE 8080
VOLUME /data
HEALTHCHECK --interval=10s --timeout=2s --start-period=5s CMD wget -qO /dev/null http://127.0.0.1:8080/health || exit 1
ENTRYPOINT ["/app"]
