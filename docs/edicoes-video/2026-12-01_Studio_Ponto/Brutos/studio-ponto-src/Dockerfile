FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY *.go ./
COPY web ./web
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/studio-ponto .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
ENV TZ=America/Sao_Paulo
ENV PORT=8080
ENV DATA_DIR=/data
WORKDIR /app
COPY --from=builder /out/studio-ponto /app/studio-ponto
RUN mkdir -p /data
VOLUME ["/data"]
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 CMD wget -qO- http://127.0.0.1:8080/health || exit 1
ENTRYPOINT ["/app/studio-ponto"]
