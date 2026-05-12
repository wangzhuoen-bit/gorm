package dao

import (
	"gorm.io/gorm"

	"gin-gorm-demo/models"
	"gin-gorm-demo/pkg/database"
)

type ProductDAO struct {
	DB *gorm.DB
}

func NewProductDAO() *ProductDAO {
	return &ProductDAO{
		DB: database.DB,
	}
}

// Create 创建产品
func (dao *ProductDAO) Create(product *models.Product) error {
	return dao.DB.Create(product).Error
}

// FindByID 根据ID查询产品
func (dao *ProductDAO) FindByID(id uint) (*models.Product, error) {
	var product models.Product
	err := dao.DB.First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// FindBySKU 根据SKU查询
func (dao *ProductDAO) FindBySKU(sku string) (*models.Product, error) {
	var product models.Product
	err := dao.DB.Where("sku = ?", sku).First(&product).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// FindByCategory 根据分类查询
func (dao *ProductDAO) FindByCategory(category string) ([]models.Product, error) {
	var products []models.Product
	err := dao.DB.Where("category = ?", category).Find(&products).Error
	return products, err
}

// FindAll 查询所有产品（分页）
func (dao *ProductDAO) FindAll(page, pageSize int) ([]models.Product, int64, error) {
	var products []models.Product
	var total int64

	offset := (page - 1) * pageSize

	if err := dao.DB.Model(&models.Product{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := dao.DB.Offset(offset).Limit(pageSize).Find(&products).Error
	return products, total, err
}

// Search 搜索产品
func (dao *ProductDAO) Search(keyword string, page, pageSize int) ([]models.Product, int64, error) {
	var products []models.Product
	var total int64

	offset := (page - 1) * pageSize

	query := dao.DB.Model(&models.Product{}).
		Where("name LIKE ? OR description LIKE ?", "%"+keyword+"%", "%"+keyword+"%")

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Offset(offset).Limit(pageSize).Find(&products).Error
	return products, total, err
}

// Update 更新产品
func (dao *ProductDAO) Update(product *models.Product) error {
	return dao.DB.Save(product).Error
}

// UpdateStock 更新库存
func (dao *ProductDAO) UpdateStock(id uint, quantity int) error {
	return dao.DB.Model(&models.Product{}).
		Where("id = ?", id).
		Update("stock", gorm.Expr("stock + ?", quantity)).Error
}

// DecreaseStock 减少库存（带检查）
func (dao *ProductDAO) DecreaseStock(id uint, quantity int) error {
	result := dao.DB.Model(&models.Product{}).
		Where("id = ? AND stock >= ?", id, quantity).
		Update("stock", gorm.Expr("stock - ?", quantity))
	
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}

// Delete 删除产品
func (dao *ProductDAO) Delete(id uint) error {
	return dao.DB.Delete(&models.Product{}, id).Error
}

// FindInStock 查询有库存的产品
func (dao *ProductDAO) FindInStock() ([]models.Product, error) {
	var products []models.Product
	err := dao.DB.Where("stock > 0").Find(&products).Error
	return products, err
}

// FindByPriceRange 根据价格范围查询
func (dao *ProductDAO) FindByPriceRange(minPrice, maxPrice float64) ([]models.Product, error) {
	var products []models.Product
	err := dao.DB.Where("price BETWEEN ? AND ?", minPrice, maxPrice).Find(&products).Error
	return products, err
}

// FindPopular 查询热门产品（根据订单项数量）
func (dao *ProductDAO) FindPopular(limit int) ([]models.Product, error) {
	var products []models.Product
	err := dao.DB.
		Select("product.*, COUNT(order_item.id) as order_count").
		Joins("JOIN order_item ON order_item.product_id = product.id").
		Group("product.id").
		Order("order_count DESC").
		Limit(limit).
		Find(&products).Error
	return products, err
}
