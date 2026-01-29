FROM golang:1.25 AS builder

WORKDIR /repo/microservices/shipping

COPY microservices/shipping/go.mod microservices/shipping/go.sum ./

COPY microservices-proto /repo/microservices-proto

RUN go mod download

COPY microservices/shipping/. .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /repo/microservices/shipping/main .

EXPOSE 50053

ENV ENV=production
ENV APPLICATION_PORT=50053

CMD ["./main"]
