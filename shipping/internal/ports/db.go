package ports

import "github.com/LucasKaiquee/microservices/shipping/internal/application/core/domain"

type DBPort interface {
	Save(shipping *domain.Shipping) error
	Get(id string) (domain.Shipping, error)
	UpdateStatus(id int64, status string) error
}
