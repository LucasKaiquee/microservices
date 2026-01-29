FROM golang:1.25 AS builder

WORKDIR /repo/microservices/order

COPY microservices/order/go.mod microservices/order/go.sum ./

COPY microservices-proto /repo/microservices-proto

RUN go mod download

COPY microservices/order/. .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /repo/microservices/order/main .

EXPOSE 50051

ENV ENV=production
ENV APPLICATION_PORT=50051

CMD ["./main"]
