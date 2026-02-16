package db

import (
	"fmt"

	"github.com/LucasKaiquee/microservices/shipping/internal/application/core/domain"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Shipping struct {
	gorm.Model
	OrderID      int64
	Status       string
	DeliveryDays int32
	Items        []ShippingItem
}

type ShippingItem struct {
	gorm.Model
	ProductCode string
	Quantity    int32
	ShippingID  uint
}

type Adapter struct {
	db *gorm.DB
}

func NewAdapter(dataSourceUrl string) (*Adapter, error) {
	db, openErr := gorm.Open(mysql.Open(dataSourceUrl), &gorm.Config{})
	if openErr != nil {
		return nil, fmt.Errorf("db connection error: %v", openErr)
	}

	err := db.AutoMigrate(&Shipping{}, &ShippingItem{})
	if err != nil {
		return nil, fmt.Errorf("db migration error: %v", err)
	}

	return &Adapter{db: db}, nil
}

func (a Adapter) Get(id string) (domain.Shipping, error) {
	var shippingEntity Shipping
	res := a.db.Preload("Items").First(&shippingEntity, id)

	var shippingItems []domain.ShippingItem
	for _, item := range shippingEntity.Items {
		shippingItems = append(shippingItems, domain.ShippingItem{
			ProductCode: item.ProductCode,
			Quantity:    item.Quantity,
		})
	}

	shipping := domain.Shipping{
		ID:           int64(shippingEntity.ID),
		OrderID:      shippingEntity.OrderID,
		Status:       shippingEntity.Status,
		DeliveryDays: shippingEntity.DeliveryDays,
		Items:        shippingItems,
		CreatedAt:    shippingEntity.CreatedAt.UnixNano(),
	}

	return shipping, res.Error
}

func (a Adapter) Save(shipping *domain.Shipping) error {
	var shippingItems []ShippingItem

	for _, item := range shipping.Items {
		shippingItems = append(shippingItems, ShippingItem{
			ProductCode: item.ProductCode,
			Quantity:    item.Quantity,
		})
	}

	shippingModel := Shipping{
		OrderID:      shipping.OrderID,
		Status:       shipping.Status,
		DeliveryDays: shipping.DeliveryDays,
		Items:        shippingItems,
	}

	res := a.db.Create(&shippingModel)

	if res.Error == nil {
		shipping.ID = int64(shippingModel.ID)
	}

	return res.Error
}

func (a Adapter) UpdateStatus(id int64, status string) error {
	return a.db.Model(&Shipping{}).Where("id = ?", id).Update("status", status).Error
}
