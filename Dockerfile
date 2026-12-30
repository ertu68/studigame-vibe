FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# CGO_ENABLED=0 works because modernc.org/sqlite is pure Go.
RUN CGO_ENABLED=0 go build -trimpath -o /out/server ./cmd/server

FROM alpine:3.24
RUN adduser -D -u 10001 app
RUN mkdir -p /data && chown app:app /data
ENV DATABASE_PATH=/data/studigame.db PORT=8080
WORKDIR /app
COPY --from=build /out/server ./server
COPY --from=build /src/static ./static
USER app
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["./server"]
