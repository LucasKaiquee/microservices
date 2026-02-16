package db

import (
	"fmt"

	"github.com/LucasKaiquee/microservices/order/internal/application/core/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Order struct {
	gorm.Model
	CustomerID int64
	Status     string
	OrderItems []OrderItem
}

type OrderItem struct {
	gorm.Model
	ProductCode string
	UnitPrice   float32
	Quantity    int32
	OrderID     uint
}

type Product struct {
    gorm.Model
    ProductCode string `gorm:"type:varchar(255);uniqueIndex"`
    Name        string `gorm:"type:varchar(255);not null"`
    Description string `gorm:"type:text"`
    Price       float32
    Stock       int32
}
 
type Adapter struct {
	db *gorm.DB
}

func NewAdapter(dataSourceUrl string) (*Adapter, error) {
	db, openErr := gorm.Open(mysql.Open(dataSourceUrl), &gorm.Config{})
	if openErr != nil {
		return nil, fmt.Errorf("db connection error: %v", openErr)
	}

	err := db.AutoMigrate(&Order{}, &OrderItem{}, &Product{})
	if err != nil {
		return nil, fmt.Errorf("db migration error: %v", err)
	}

	return &Adapter{db: db}, nil
}

func (a Adapter) Get(id string) (domain.Order, error) {
	var orderEntity Order
	res := a.db.Preload("OrderItems").First(&orderEntity, id)

	var orderItems []domain.OrderItem
	for _, orderItem := range orderEntity.OrderItems {
		orderItems = append(orderItems, domain.OrderItem{
			ProductCode: orderItem.ProductCode,
			UnitPrice:   orderItem.UnitPrice,
			Quantity:    orderItem.Quantity,
		})
	}

	order := domain.Order{
		ID:         int64(orderEntity.ID),
		CustomerID: orderEntity.CustomerID,
		Status:     orderEntity.Status,
		OrderItems: orderItems,
		CreatedAt:  orderEntity.CreatedAt.UnixNano(),
	}

	return order, res.Error
}

func (a Adapter) Save(order *domain.Order) error {
	// Validate that all products exist
	if err := a.ValidateProductsExist(order.OrderItems); err != nil {
		return err
	}

	var orderItems []OrderItem

	for _, orderItem := range order.OrderItems {
		orderItems = append(orderItems, OrderItem{
			ProductCode: orderItem.ProductCode,
			UnitPrice:   orderItem.UnitPrice,
			Quantity:    orderItem.Quantity,
		})
	}

	orderModel := Order{
		CustomerID: order.CustomerID,
		Status:     order.Status,
		OrderItems: orderItems,
	}

	res := a.db.Create(&orderModel)

	if res.Error == nil {
		order.ID = int64(orderModel.ID)
	}

	return res.Error
}

func (a Adapter) ValidateProductsExist(orderItems []domain.OrderItem) error {
	for _, orderItem := range orderItems {
		var product Product
		result := a.db.Where("product_code = ?", orderItem.ProductCode).First(&product)

		if result.Error == gorm.ErrRecordNotFound {
			return status.Errorf(codes.NotFound, "Product with code '%s' not found in inventory", orderItem.ProductCode)
		}

		if result.Error != nil {
			return result.Error
		}
	}
	return nil
}

func (a Adapter) UpdateStatus(id int64, status string) error {
	return a.db.Model(&Order{}).Where("id = ?", id).Update("status", status).Error
}
