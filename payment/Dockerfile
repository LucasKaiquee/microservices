FROM golang:1.25 AS builder

WORKDIR /repo/microservices/payment

COPY microservices/payment/go.mod microservices/payment/go.sum ./

COPY microservices-proto /repo/microservices-proto

RUN go mod download

COPY microservices/payment/. .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o payment ./cmd/main.go

FROM scratch
COPY --from=builder /repo/microservices/payment/payment ./payment
CMD ["./payment"]