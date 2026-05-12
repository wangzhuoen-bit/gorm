package models

import (
	"gorm.io/gorm"
)

// OrderItem 订单项模型 - 多对多关联的中间表
type OrderItem struct {
	BaseModel
	OrderID   uint    `gorm:"not null;index" json:"order_id"`
	Order     Order   `gorm:"constraint:OnDelete:CASCADE" json:"order,omitempty"`
	ProductID uint    `gorm:"not null;index" json:"product_id"`
	Product   Product `gorm:"constraint:OnDelete:RESTRICT" json:"product,omitempty"`
	Quantity  int     `gorm:"type:int;not null;check:quantity > 0" json:"quantity"`
	Price     float64 `gorm:"type:decimal(10,2);not null" json:"price"`
	Subtotal  float64 `gorm:"type:decimal(10,2);not null" json:"subtotal"`
}

// BeforeCreate 订单项创建前的钩子
func (oi *OrderItem) BeforeCreate(tx *gorm.DB) error {
	// 自动计算小计
	oi.Subtotal = oi.Price * float64(oi.Quantity)
	return nil
}

func (OrderItem) TableName() string {
	return "order_item"
}
