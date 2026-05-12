package models

// Product 产品模型
type Product struct {
	BaseModel
	Name        string  `gorm:"type:varchar(100);not null;index" json:"name" binding:"required"`
	Description string  `gorm:"type:text" json:"description"`
	Price       float64 `gorm:"type:decimal(10,2);not null" json:"price" binding:"required,gt=0"`
	Stock       int     `gorm:"type:int;default:0;check:stock >= 0" json:"stock"`
	Category    string  `gorm:"type:varchar(50);index" json:"category"`
	SKU         string  `gorm:"type:varchar(50);uniqueIndex" json:"sku"`
	Status      int     `gorm:"type:tinyint;default:1;comment:1:on_sale, 0:off_sale" json:"status"`
	
	// 一对多关联：产品有多个订单项
	OrderItems  []OrderItem `gorm:"foreignKey:ProductID" json:"order_items,omitempty"`
}

func (Product) TableName() string {
	return "product"
}
