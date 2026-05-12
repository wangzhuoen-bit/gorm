package models

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	BaseModel
	Username    string     `gorm:"type:varchar(50);uniqueIndex;not null" json:"username" binding:"required"`
	Email       string     `gorm:"type:varchar(100);uniqueIndex;not null" json:"email" binding:"required,email"`
	Password    string     `gorm:"type:varchar(255);not null" json:"-" binding:"required"` // json:"-" 不返回密码
	Phone       string     `gorm:"type:varchar(20)" json:"phone"`
	Age         int        `gorm:"type:int;check:age >= 0" json:"age"`
	Status      int        `gorm:"type:tinyint;default:1;comment:1:active, 0:inactive" json:"status"`
	LastLoginAt *time.Time `json:"last_login_at"`
	
	// 一对一关联：用户有一个地址
	Address     Address    `gorm:"foreignKey:UserID" json:"address,omitempty"`
	AddressID   uint       `gorm:"index" json:"address_id,omitempty"`
	
	// 一对多关联：用户有多个订单
	Orders      []Order    `gorm:"foreignKey:UserID" json:"orders,omitempty"`
	
	// 多对多关联：用户有多个角色
	Roles       []Role     `gorm:"many2many:user_roles;" json:"roles,omitempty"`
}

// BeforeCreate 用户创建前的钩子
func (u *User) BeforeCreate(tx *gorm.DB) error {
	// 可以在这里添加密码加密等逻辑
	return nil
}

// TableName 指定表名
func (User) TableName() string {
	return "user"
}
