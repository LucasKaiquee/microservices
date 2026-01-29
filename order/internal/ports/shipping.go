package ports

import "github.com/LucasKaiquee/microservices/order/internal/application/core/domain"

type ShippingPort interface {
	CreateShipping(order *domain.Order) (int32, error)
}
