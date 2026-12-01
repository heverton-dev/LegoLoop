FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod ./
COPY *.go ./
COPY web ./web
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /studio-terminal .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /studio-terminal /app/studio-terminal
RUN mkdir -p /data
ENV PORT=8080
ENV DATA_DIR=/data
EXPOSE 8080
CMD ["/app/studio-terminal"]
