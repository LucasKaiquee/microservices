package api

import (
	"github.com/LucasKaiquee/microservices/order/internal/application/core/domain"
	"github.com/LucasKaiquee/microservices/order/internal/ports"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Application struct {
	db       ports.DBPort
	payment  ports.PaymentPort
	shipping ports.ShippingPort
}

func NewApplication(db ports.DBPort, payment ports.PaymentPort, shipping ports.ShippingPort) *Application {
	return &Application{
		db:       db,
		payment:  payment,
		shipping: shipping,
	}
}

func (a Application) PlaceOrder(order domain.Order) (domain.Order, error) {
	if order.TotalItems() > 50 {
		return domain.Order{}, status.Errorf(codes.InvalidArgument, "Order cannot have more than 50 items in total.")
	}
	err := a.db.Save(&order)
	if err != nil {
		return domain.Order{}, err
	}
	paymentErr := a.payment.Charge(&order)
	if paymentErr != nil {
		a.db.UpdateStatus(order.ID, "Canceled")
		return domain.Order{}, paymentErr
	}
	a.db.UpdateStatus(order.ID, "Paid")

	deliveryDays, shippingErr := a.shipping.CreateShipping(&order)
	if shippingErr != nil {
		a.db.UpdateStatus(order.ID, "Shipped")
		return order, nil
	}

	a.db.UpdateStatus(order.ID, "Shipped")
	order.Status = "Shipped"

	_ = deliveryDays

	return order, nil
}