FROM golang:1.26.1-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /ozon-server ./cmd/server/

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /ozon-server .

EXPOSE 8080

CMD ["./ozon-server", "-storage-type=memory", "-http-port=8080"]

