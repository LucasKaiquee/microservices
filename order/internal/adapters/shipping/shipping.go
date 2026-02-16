package shipping_adapter

import (
	"context"
	"log"
	"time"

	"github.com/LucasKaiquee/microservices-proto/golang/shipping"
	"github.com/LucasKaiquee/microservices/order/internal/application/core/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	grpc_retry "github.com/grpc-ecosystem/go-grpc-middleware/retry"
)

type Adapter struct {
	shipping shipping.ShippingClient
}

func NewAdapter(shippingServiceUrl string) (*Adapter, error) {
	var opts []grpc.DialOption
	opts = append(opts,
		grpc.WithUnaryInterceptor(grpc_retry.UnaryClientInterceptor(
			grpc_retry.WithCodes(codes.Unavailable, codes.ResourceExhausted),
			grpc_retry.WithMax(5),
			grpc_retry.WithBackoff(grpc_retry.BackoffLinear(time.Second)),
		)))

	opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))

	conn, err := grpc.Dial(shippingServiceUrl, opts...)
	if err != nil {
		return nil, err
	}

	client := shipping.NewShippingClient(conn)
	return &Adapter{shipping: client}, nil
}

func (a *Adapter) CreateShipping(order *domain.Order) (int32, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var shippingItems []*shipping.ShippingItem
	for _, orderItem := range order.OrderItems {
		shippingItems = append(shippingItems, &shipping.ShippingItem{
			ProductCode: orderItem.ProductCode,
			Quantity:    orderItem.Quantity,
		})
	}

	response, err := a.shipping.Create(ctx, &shipping.CreateShippingRequest{
		OrderId: order.ID,
		Items:   shippingItems,
	})

	if err != nil {
		if status.Code(err) == codes.DeadlineExceeded {
			log.Println("O serviço de shipping demorou muito para responder.")
		}
		return 0, err
	}

	return response.DeliveryDays, nil
}
