package domain

import "time"

type ShippingItem struct {
	ProductCode string `json:"product_code"`
	Quantity    int32  `json:"quantity"`
}

type Shipping struct {
	ID           int64           `json:"id"`
	OrderID      int64           `json:"order_id"`
	Status       string          `json:"status"`
	DeliveryDays int32           `json:"delivery_days"`
	Items        []ShippingItem  `json:"items"`
	CreatedAt    int64           `json:"created_at"`
}

func NewShipping(orderID int64, items []ShippingItem) Shipping {
	deliveryDays := CalculateDeliveryDays(items)
	return Shipping{
		OrderID:      orderID,
		Status:       "Pending",
		DeliveryDays: deliveryDays,
		Items:        items,
		CreatedAt:    time.Now().Unix(),
	}
}

func CalculateDeliveryDays(items []ShippingItem) int32 {
	var totalItems int32
	for _, item := range items {
		totalItems += item.Quantity
	}

	deliveryDays := int32(1)

	if totalItems > 5 {
		additionalDays := (totalItems - 1) / 5 
		deliveryDays += additionalDays
	}

	return deliveryDays
}

func (s *Shipping) TotalItems() int32 {
	var totalItems int32
	for _, item := range s.Items {
		totalItems += item.Quantity
	}
	return totalItems
}
