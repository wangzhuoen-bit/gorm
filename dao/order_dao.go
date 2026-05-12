package dao

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"gin-gorm-demo/models"
	"gin-gorm-demo/pkg/database"
)

type OrderDAO struct {
	DB *gorm.DB
}

func NewOrderDAO() *OrderDAO {
	return &OrderDAO{
		DB: database.DB,
	}
}

// Create 创建订单
func (dao *OrderDAO) Create(order *models.Order) error {
	return dao.DB.Create(order).Error
}

// CreateWithItems 创建订单及其订单项（关联创建）
func (dao *OrderDAO) CreateWithItems(order *models.Order, items []models.OrderItem) error {
	return dao.DB.Transaction(func(tx *gorm.DB) error {
		// 创建订单
		if err := tx.Create(order).Error; err != nil {
			return err
		}

		// 创建订单项
		for i := range items {
			items[i].OrderID = order.ID
		}

		if err := tx.Create(&items).Error; err != nil {
			return err
		}

		return nil
	})
}

// FindByID 根据ID查询订单
func (dao *OrderDAO) FindByID(id uint) (*models.Order, error) {
	var order models.Order
	err := dao.DB.First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// FindByOrderNo 根据订单号查询
func (dao *OrderDAO) FindByOrderNo(orderNo string) (*models.Order, error) {
	var order models.Order
	err := dao.DB.Where("order_no = ?", orderNo).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// FindByUserID 查询用户的订单
func (dao *OrderDAO) FindByUserID(userID uint) ([]models.Order, error) {
	var orders []models.Order
	err := dao.DB.Where("user_id = ?", userID).Find(&orders).Error
	return orders, err
}

// FindWithDetails 查询订单详情（包含订单项和产品信息）
func (dao *OrderDAO) FindWithDetails(id uint) (*models.Order, error) {
	var order models.Order
	err := dao.DB.Preload("OrderItems.Product").
		Preload("User").
		First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// FindWithPreloadChain 链式预加载
func (dao *OrderDAO) FindWithPreloadChain(id uint) (*models.Order, error) {
	var order models.Order
	err := dao.DB.Preload(clause.Associations).First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// Update 更新订单
func (dao *OrderDAO) Update(order *models.Order) error {
	return dao.DB.Save(order).Error
}

// UpdateStatus 更新订单状态
func (dao *OrderDAO) UpdateStatus(id uint, status int) error {
	return dao.DB.Model(&models.Order{}).
		Where("id = ?", id).
		Update("status", status).Error
}

// UpdateStatusWithCondition 条件更新
func (dao *OrderDAO) UpdateStatusWithCondition(id uint, oldStatus, newStatus int) error {
	result := dao.DB.Model(&models.Order{}).
		Where("id = ? AND status = ?", id, oldStatus).
		Update("status", newStatus)
	
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}

// Delete 删除订单
func (dao *OrderDAO) Delete(id uint) error {
	return dao.DB.Delete(&models.Order{}, id).Error
}

// FindByStatus 根据状态查询订单
func (dao *OrderDAO) FindByStatus(status int, page, pageSize int) ([]models.Order, int64, error) {
	var orders []models.Order
	var total int64

	offset := (page - 1) * pageSize

	query := dao.DB.Model(&models.Order{}).Where("status = ?", status)
	
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Offset(offset).Limit(pageSize).Find(&orders).Error
	return orders, total, err
}

// FindByDateRange 根据日期范围查询
func (dao *OrderDAO) FindByDateRange(startDate, endDate string) ([]models.Order, error) {
	var orders []models.Order
	err := dao.DB.Where("created_at BETWEEN ? AND ?", startDate, endDate).
		Find(&orders).Error
	return orders, err
}

// CalculateTotalAmount 计算用户订单总金额
func (dao *OrderDAO) CalculateTotalAmount(userID uint) (float64, error) {
	var total float64
	err := dao.DB.Model(&models.Order{}).
		Where("user_id = ?", userID).
		Select("COALESCE(SUM(total_amount), 0)").
		Scan(&total).Error
	return total, err
}

// Statistics 订单统计
func (dao *OrderDAO) Statistics() (map[string]interface{}, error) {
	var result struct {
		TotalOrders    int64   `json:"total_orders"`
		TotalAmount    float64 `json:"total_amount"`
		PendingOrders  int64   `json:"pending_orders"`
		CompletedOrders int64  `json:"completed_orders"`
	}

	err := dao.DB.Model(&models.Order{}).
		Select(`
			COUNT(*) as total_orders,
			COALESCE(SUM(total_amount), 0) as total_amount,
			SUM(CASE WHEN status = 0 THEN 1 ELSE 0 END) as pending_orders,
			SUM(CASE WHEN status = 3 THEN 1 ELSE 0 END) as completed_orders
		`).
		Scan(&result).Error

	return map[string]interface{}{
		"total_orders":     result.TotalOrders,
		"total_amount":     result.TotalAmount,
		"pending_orders":   result.PendingOrders,
		"completed_orders": result.CompletedOrders,
	}, err
}

// Joins 使用JOIN查询
func (dao *OrderDAO) Joins(username string) ([]models.Order, error) {
	var orders []models.Order
	err := dao.DB.Model(&models.Order{}).
		Joins("JOIN user ON user.id = order.user_id").
		Where("user.username = ?", username).
		Find(&orders).Error
	return orders, err
}

// SubQuery 子查询
func (dao *OrderDAO) SubQuery(minAmount float64) ([]models.Order, error) {
	var orders []models.Order
	err := dao.DB.Where("total_amount > (?)",
		dao.DB.Model(&models.Order{}).
			Select("AVG(total_amount)").
			Where("total_amount > ?", minAmount)).
		Find(&orders).Error
	return orders, err
}
