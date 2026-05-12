package models

import (
	"math/rand"
	"time"

	"gorm.io/gorm"
)

// Order 订单模型
type Order struct {
	BaseModel
	OrderNo     string       `gorm:"type:varchar(50);uniqueIndex;not null" json:"order_no"`
	UserID      uint         `gorm:"not null;index" json:"user_id"`
	User        User         `gorm:"constraint:OnDelete:CASCADE" json:"user,omitempty"`
	TotalAmount float64      `gorm:"type:decimal(10,2);not null" json:"total_amount"`
	Status      int          `gorm:"type:tinyint;default:0;comment:0:pending, 1:paid, 2:shipped, 3:completed, 4:cancelled" json:"status"`
	PaymentTime *time.Time   `json:"payment_time,omitempty"`
	ShipTime    *time.Time   `json:"ship_time,omitempty"`
	Remark      string       `gorm:"type:text" json:"remark"`
	
	// 一对多关联：订单有多个订单项
	OrderItems  []OrderItem  `gorm:"foreignKey:OrderID" json:"order_items,omitempty"`
}

// BeforeCreate 订单创建前的钩子
func (o *Order) BeforeCreate(tx *gorm.DB) error {
	// 自动生成订单号
	if o.OrderNo == "" {
		o.OrderNo = generateOrderNo()
	}
	return nil
}

// generateOrderNo 生成订单号
func generateOrderNo() string {
	return "ORD" + time.Now().Format("20060102150405") + "-" + randomString(6)
}

// randomString 生成随机字符串
func randomString(n int) string {
	const letters = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

func (Order) TableName() string {
	return "order"
}
