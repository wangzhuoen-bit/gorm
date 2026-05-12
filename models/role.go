package models

// Role 角色模型 - 多对多关联示例
type Role struct {
	BaseModel
	Name        string `gorm:"type:varchar(50);uniqueIndex;not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	
	// 多对多关联：角色有多个用户
	Users       []User `gorm:"many2many:user_roles;" json:"users,omitempty"`
}

func (Role) TableName() string {
	return "role"
}
