package models

// Address 地址模型 - 一对一关联示例
type Address struct {
	BaseModel
	UserID      uint   `gorm:"not null;index" json:"user_id"`
	Province    string `gorm:"type:varchar(50);not null" json:"province"`
	City        string `gorm:"type:varchar(50);not null" json:"city"`
	District    string `gorm:"type:varchar(50);not null" json:"district"`
	Detail      string `gorm:"type:varchar(255);not null" json:"detail"`
	ZipCode     string `gorm:"type:varchar(20)" json:"zip_code"`
	IsDefault   bool   `gorm:"type:tinyint(1);default:0" json:"is_default"`
}

func (Address) TableName() string {
	return "address"
}
