package service

import (
	"errors"

	"gin-gorm-demo/dao"
	"gin-gorm-demo/models"
)

type ProductService struct {
	ProductDAO *dao.ProductDAO
}

func NewProductService() *ProductService {
	return &ProductService{
		ProductDAO: dao.NewProductDAO(),
	}
}

// CreateProduct 创建产品
func (s *ProductService) CreateProduct(product *models.Product) error {
	// 检查SKU是否已存在
	_, err := s.ProductDAO.FindBySKU(product.SKU)
	if err == nil {
		return errors.New("SKU already exists")
	}

	// 验证价格
	if product.Price <= 0 {
		return errors.New("price must be greater than 0")
	}

	// 验证库存
	if product.Stock < 0 {
		return errors.New("stock cannot be negative")
	}

	return s.ProductDAO.Create(product)
}

// GetProductByID 根据ID获取产品
func (s *ProductService) GetProductByID(id uint) (*models.Product, error) {
	return s.ProductDAO.FindByID(id)
}

// GetProductBySKU 根据SKU获取产品
func (s *ProductService) GetProductBySKU(sku string) (*models.Product, error) {
	return s.ProductDAO.FindBySKU(sku)
}

// GetProductList 获取产品列表
func (s *ProductService) GetProductList(page, pageSize int) ([]models.Product, int64, error) {
	return s.ProductDAO.FindAll(page, pageSize)
}

// SearchProducts 搜索产品
func (s *ProductService) SearchProducts(keyword string, page, pageSize int) ([]models.Product, int64, error) {
	return s.ProductDAO.Search(keyword, page, pageSize)
}

// GetProductsByCategory 根据分类获取产品
func (s *ProductService) GetProductsByCategory(category string) ([]models.Product, error) {
	return s.ProductDAO.FindByCategory(category)
}

// UpdateProduct 更新产品
func (s *ProductService) UpdateProduct(product *models.Product) error {
	// 验证价格
	if product.Price <= 0 {
		return errors.New("price must be greater than 0")
	}

	// 验证库存
	if product.Stock < 0 {
		return errors.New("stock cannot be negative")
	}

	return s.ProductDAO.Update(product)
}

// UpdateProductStock 更新产品库存
func (s *ProductService) UpdateProductStock(id uint, quantity int) error {
	product, err := s.ProductDAO.FindByID(id)
	if err != nil {
		return errors.New("product not found")
	}

	newStock := product.Stock + quantity
	if newStock < 0 {
		return errors.New("insufficient stock")
	}

	return s.ProductDAO.UpdateStock(id, quantity)
}

// DecreaseProductStock 减少产品库存
func (s *ProductService) DecreaseProductStock(id uint, quantity int) error {
	return s.ProductDAO.DecreaseStock(id, quantity)
}

// DeleteProduct 删除产品
func (s *ProductService) DeleteProduct(id uint) error {
	// 检查产品是否有关联的订单项
	// 这里可以添加业务逻辑检查
	return s.ProductDAO.Delete(id)
}

// GetInStockProducts 获取有库存的产品
func (s *ProductService) GetInStockProducts() ([]models.Product, error) {
	return s.ProductDAO.FindInStock()
}

// GetProductsByPriceRange 根据价格范围获取产品
func (s *ProductService) GetProductsByPriceRange(minPrice, maxPrice float64) ([]models.Product, error) {
	if minPrice < 0 || maxPrice < 0 || minPrice > maxPrice {
		return nil, errors.New("invalid price range")
	}

	return s.ProductDAO.FindByPriceRange(minPrice, maxPrice)
}

// GetPopularProducts 获取热门产品
func (s *ProductService) GetPopularProducts(limit int) ([]models.Product, error) {
	if limit <= 0 {
		limit = 10
	}
	return s.ProductDAO.FindPopular(limit)
}
