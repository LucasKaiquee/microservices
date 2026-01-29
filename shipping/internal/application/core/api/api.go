package api

import (
	"github.com/LucasKaiquee/microservices/shipping/internal/application/core/domain"
	"github.com/LucasKaiquee/microservices/shipping/internal/ports"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Application struct {
	db ports.DBPort
}

func NewApplication(db ports.DBPort) *Application {
	return &Application{
		db: db,
	}
}

func (a Application) CreateShipping(shipping domain.Shipping) (domain.Shipping, error) {
	if shipping.TotalItems() > 100 {
		return domain.Shipping{}, status.Errorf(codes.InvalidArgument, "Shipping cannot contain more than 100 items in total.")
	}

	if len(shipping.Items) == 0 {
		return domain.Shipping{}, status.Errorf(codes.InvalidArgument, "Shipping must contain at least one item.")
	}

	err := a.db.Save(&shipping)
	if err != nil {
		return domain.Shipping{}, err
	}

	a.db.UpdateStatus(shipping.ID, "Created")

	return shipping, nil
}
