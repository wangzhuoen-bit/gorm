package service

import (
	"errors"
	"fmt"
	"time"

	"gin-gorm-demo/dao"
	"gin-gorm-demo/models"
)

type OrderService struct {
	OrderDAO   *dao.OrderDAO
	ProductDAO *dao.ProductDAO
	UserDAO    *dao.UserDAO
}

func NewOrderService() *OrderService {
	return &OrderService{
		OrderDAO:   dao.NewOrderDAO(),
		ProductDAO: dao.NewProductDAO(),
		UserDAO:    dao.NewUserDAO(),
	}
}

// CreateOrder 创建订单
func (s *OrderService) CreateOrder(order *models.Order, items []models.OrderItem) error {
	// 验证用户是否存在
	_, err := s.UserDAO.FindByID(order.UserID)
	if err != nil {
		return errors.New("user not found")
	}

	// 计算订单总金额
	var totalAmount float64
	for i := range items {
		// 查询产品信息
		product, err := s.ProductDAO.FindByID(items[i].ProductID)
		if err != nil {
			return fmt.Errorf("product not found: %d", items[i].ProductID)
		}

		// 检查库存
		if product.Stock < items[i].Quantity {
			return fmt.Errorf("insufficient stock for product: %s", product.Name)
		}

		// 设置价格
		items[i].Price = product.Price
		items[i].Subtotal = product.Price * float64(items[i].Quantity)
		totalAmount += items[i].Subtotal
	}

	order.TotalAmount = totalAmount
	order.Status = 0 // pending

	// 使用事务创建订单和订单项
	return s.OrderDAO.CreateWithItems(order, items)
}

// GetOrderByID 根据ID获取订单
func (s *OrderService) GetOrderByID(id uint) (*models.Order, error) {
	return s.OrderDAO.FindByID(id)
}

// GetOrderDetails 获取订单详情
func (s *OrderService) GetOrderDetails(id uint) (*models.Order, error) {
	return s.OrderDAO.FindWithDetails(id)
}

// GetUserOrders 获取用户订单列表
func (s *OrderService) GetUserOrders(userID uint, page, pageSize int) ([]models.Order, int64, error) {
	// 验证用户是否存在
	_, err := s.UserDAO.FindByID(userID)
	if err != nil {
		return nil, 0, errors.New("user not found")
	}

	orders, err := s.OrderDAO.FindByUserID(userID)
	if err != nil {
		return nil, 0, err
	}

	// 手动分页
	total := int64(len(orders))
	start := (page - 1) * pageSize
	end := start + pageSize

	if int64(start) >= total {
		return []models.Order{}, total, nil
	}
	if int64(end) > total {
		end = int(total)
	}

	return orders[start:end], total, nil
}

// PayOrder 支付订单
func (s *OrderService) PayOrder(id uint) error {
	order, err := s.OrderDAO.FindByID(id)
	if err != nil {
		return errors.New("order not found")
	}

	// 检查订单状态
	if order.Status != 0 {
		return errors.New("order is not pending")
	}

	// 更新订单状态和支付时间
	now := time.Now()
	order.Status = 1 // paid
	order.PaymentTime = &now

	return s.OrderDAO.Update(order)
}

// ShipOrder 发货
func (s *OrderService) ShipOrder(id uint) error {
	// 使用条件更新，确保只有已支付的订单才能发货
	err := s.OrderDAO.UpdateStatusWithCondition(id, 1, 2)
	if err != nil {
		return errors.New("order cannot be shipped")
	}

	now := time.Now()
	return s.OrderDAO.DB.Model(&models.Order{}).Where("id = ?", id).Update("ship_time", &now).Error
}

// CompleteOrder 完成订单
func (s *OrderService) CompleteOrder(id uint) error {
	return s.OrderDAO.UpdateStatusWithCondition(id, 2, 3)
}

// CancelOrder 取消订单
func (s *OrderService) CancelOrder(id uint) error {
	order, err := s.OrderDAO.FindByID(id)
	if err != nil {
		return errors.New("order not found")
	}

	// 只有待支付或已支付的订单可以取消
	if order.Status > 1 {
		return errors.New("order cannot be cancelled")
	}

	// 恢复库存
	orderDetails, err := s.OrderDAO.FindWithDetails(id)
	if err == nil {
		for _, item := range orderDetails.OrderItems {
			_ = s.ProductDAO.UpdateStock(item.ProductID, item.Quantity)
		}
	}

	return s.OrderDAO.UpdateStatus(id, 4) // cancelled
}

// GetOrderStatistics 获取订单统计
func (s *OrderService) GetOrderStatistics() (map[string]interface{}, error) {
	return s.OrderDAO.Statistics()
}

// GetUserOrderTotal 获取用户订单总金额
func (s *OrderService) GetUserOrderTotal(userID uint) (float64, error) {
	return s.OrderDAO.CalculateTotalAmount(userID)
}

// GetOrdersByStatus 根据状态获取订单
func (s *OrderService) GetOrdersByStatus(status int, page, pageSize int) ([]models.Order, int64, error) {
	return s.OrderDAO.FindByStatus(status, page, pageSize)
}

// GetOrdersByDateRange 根据日期范围获取订单
func (s *OrderService) GetOrdersByDateRange(startDate, endDate string) ([]models.Order, error) {
	return s.OrderDAO.FindByDateRange(startDate, endDate)
}
