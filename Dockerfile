FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o picobeacon .

FROM alpine:latest
WORKDIR /app
RUN apk --no-cache add ca-certificates
COPY --from=builder /app/picobeacon .
EXPOSE 8080
VOLUME ["/app/data"]
ENTRYPOINT ["./picobeacon"]
