package dao

import (
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"gin-gorm-demo/models"
	"gin-gorm-demo/pkg/database"
)

type UserDAO struct {
	DB *gorm.DB
}

func NewUserDAO() *UserDAO {
	return &UserDAO{
		DB: database.DB,
	}
}

// Create 创建用户
func (dao *UserDAO) Create(user *models.User) error {
	return dao.DB.Create(user).Error
}

// CreateBatch 批量创建用户
func (dao *UserDAO) CreateBatch(users []models.User) error {
	return dao.DB.Create(&users).Error
}

// CreateWithUpsert 使用Upsert创建或更新
func (dao *UserDAO) CreateWithUpsert(user *models.User) error {
	return dao.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "username"}},
		DoUpdates: clause.AssignmentColumns([]string{"email", "phone", "status"}),
	}).Create(user).Error
}

// FindByID 根据ID查询用户
func (dao *UserDAO) FindByID(id uint) (*models.User, error) {
	var user models.User
	err := dao.DB.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByUsername 根据用户名查询
func (dao *UserDAO) FindByUsername(username string) (*models.User, error) {
	var user models.User
	err := dao.DB.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByEmail 根据邮箱查询
func (dao *UserDAO) FindByEmail(email string) (*models.User, error) {
	var user models.User
	err := dao.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindAll 查询所有用户（支持分页）
func (dao *UserDAO) FindAll(page, pageSize int) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	offset := (page - 1) * pageSize

	// 查询总数
	if err := dao.DB.Model(&models.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	err := dao.DB.Offset(offset).Limit(pageSize).Find(&users).Error
	return users, total, err
}

// FindWithConditions 条件查询示例
func (dao *UserDAO) FindWithConditions(username, email string, status int, page, pageSize int) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	query := dao.DB.Model(&models.User{})

	// 链式条件
	if username != "" {
		query = query.Where("username LIKE ?", "%"+username+"%")
	}
	if email != "" {
		query = query.Where("email LIKE ?", "%"+email+"%")
	}
	if status >= 0 {
		query = query.Where("status = ?", status)
	}

	// 查询总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Find(&users).Error
	return users, total, err
}

// FindWithPreload 预加载关联数据
func (dao *UserDAO) FindWithPreload(id uint) (*models.User, error) {
	var user models.User
	err := dao.DB.Preload("Address").Preload("Orders").Preload("Roles").First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Update 更新用户
func (dao *UserDAO) Update(user *models.User) error {
	return dao.DB.Save(user).Error
}

// UpdateSelective 选择性更新（只更新非零值字段）
func (dao *UserDAO) UpdateSelective(user *models.User) error {
	return dao.DB.Model(user).Updates(user).Error
}

// UpdateFields 更新指定字段
func (dao *UserDAO) UpdateFields(id uint, updates map[string]interface{}) error {
	return dao.DB.Model(&models.User{}).Where("id = ?", id).Updates(updates).Error
}

// UpdateWithExpr 使用表达式更新
func (dao *UserDAO) UpdateWithExpr(id uint) error {
	return dao.DB.Model(&models.User{}).Where("id = ?", id).Update("status", gorm.Expr("status + ?", 1)).Error
}

// Delete 删除用户（软删除）
func (dao *UserDAO) Delete(id uint) error {
	return dao.DB.Delete(&models.User{}, id).Error
}

// DeletePermanent 永久删除
func (dao *UserDAO) DeletePermanent(id uint) error {
	return dao.DB.Unscoped().Delete(&models.User{}, id).Error
}

// DeleteBatch 批量删除
func (dao *UserDAO) DeleteBatch(ids []uint) error {
	return dao.DB.Delete(&models.User{}, ids).Error
}

// FindDeleted 查询已删除的用户
func (dao *UserDAO) FindDeleted() ([]models.User, error) {
	var users []models.User
	err := dao.DB.Unscoped().Find(&users).Error
	return users, err
}

// Restore 恢复已删除的用户
func (dao *UserDAO) Restore(id uint) error {
	return dao.DB.Unscoped().Model(&models.User{}).Where("id = ?", id).Update("deleted_at", nil).Error
}

// Transaction 事务示例
func (dao *UserDAO) Transaction(user *models.User, address *models.Address) error {
	return dao.DB.Transaction(func(tx *gorm.DB) error {
		// 创建用户
		if err := tx.Create(user).Error; err != nil {
			return err
		}

		// 创建地址
		address.UserID = user.ID
		if err := tx.Create(address).Error; err != nil {
			return err
		}

		return nil
	})
}

// NestedTransaction 嵌套事务示例
func (dao *UserDAO) NestedTransaction(user *models.User) error {
	return dao.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}

		// 嵌套事务
		return tx.Transaction(func(tx2 *gorm.DB) error {
			// 在嵌套事务中执行操作
			return tx2.Model(user).Update("status", 1).Error
		})
	})
}

// RawQuery 原生SQL查询
func (dao *UserDAO) RawQuery() ([]models.User, error) {
	var users []models.User
	err := dao.DB.Raw("SELECT * FROM user WHERE status = ?", 1).Scan(&users).Error
	return users, err
}

// Exec 执行原生SQL
func (dao *UserDAO) Exec(status int) error {
	return dao.DB.Exec("UPDATE user SET status = ? WHERE id > ?", status, 0).Error
}

// Pluck 查询单列
func (dao *UserDAO) Pluck() ([]string, error) {
	var usernames []string
	err := dao.DB.Model(&models.User{}).Pluck("username", &usernames).Error
	return usernames, err
}

// Count 统计数量
func (dao *UserDAO) Count() (int64, error) {
	var count int64
	err := dao.DB.Model(&models.User{}).Count(&count).Error
	return count, err
}

// GroupBy 分组统计
func (dao *UserDAO) GroupBy() ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	err := dao.DB.Model(&models.User{}).
		Select("status, COUNT(*) as count").
		Group("status").
		Scan(&results).Error
	return results, err
}

// OrderBy 排序查询
func (dao *UserDAO) OrderBy(field string, order string) ([]models.User, error) {
	var users []models.User
	err := dao.DB.Order(fmt.Sprintf("%s %s", field, order)).Find(&users).Error
	return users, err
}

// Distinct 去重查询
func (dao *UserDAO) Distinct() ([]string, error) {
	var emails []string
	err := dao.DB.Model(&models.User{}).Distinct("email").Pluck("email", &emails).Error
	return emails, err
}

// Having 分组后筛选
func (dao *UserDAO) Having(minCount int) ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	err := dao.DB.Model(&models.User{}).
		Select("status, COUNT(*) as count").
		Group("status").
		Having("count > ?", minCount).
		Scan(&results).Error
	return results, err
}

// Scopes 使用Scopes复用查询逻辑
func (dao *UserDAO) Scopes(status int) ([]models.User, error) {
	var users []models.User
	err := dao.DB.Scopes(ActiveUsers(status)).Find(&users).Error
	return users, err
}

// ActiveUsers Scope函数
func ActiveUsers(status int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("status = ?", status)
	}
}

// FirstOrCreate 查找或创建
func (dao *UserDAO) FirstOrCreate(user *models.User) error {
	return dao.DB.Where("username = ?", user.Username).
		FirstOrCreate(user).Error
}

// FindOrCreate 查找或创建（返回是否创建）
func (dao *UserDAO) FindOrCreate(user *models.User) (bool, error) {
	result := dao.DB.Where("username = ?", user.Username).
		FirstOrCreate(user)
	return result.RowsAffected > 0, result.Error
}

// Attrs 使用Attrs设置默认值
func (dao *UserDAO) Attrs(user *models.User) error {
	return dao.DB.Where("username = ?", user.Username).
		Attrs(models.User{Status: 1}).
		FirstOrCreate(user).Error
}

// Assign 使用Assign覆盖属性
func (dao *UserDAO) Assign(user *models.User) error {
	return dao.DB.Where("username = ?", user.Username).
		Assign(models.User{Email: "default@example.com"}).
		FirstOrCreate(user).Error
}

// LockForUpdate 悲观锁
func (dao *UserDAO) LockForUpdate(id uint) (*models.User, error) {
	var user models.User
	err := dao.DB.Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// OptimisticLock 乐观锁（需要在模型中添加Version字段）
// func (dao *UserDAO) OptimisticLock(user *models.User) error {
// 	return dao.DB.Save(user).Error
// }
