package service

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"gin-gorm-demo/dao"
	"gin-gorm-demo/models"
)

type UserService struct {
	UserDAO *dao.UserDAO
}

func NewUserService() *UserService {
	return &UserService{
		UserDAO: dao.NewUserDAO(),
	}
}

// Register 用户注册
func (s *UserService) Register(user *models.User) error {
	// 检查用户名是否已存在
	_, err := s.UserDAO.FindByUsername(user.Username)
	if err == nil {
		return errors.New("username already exists")
	}

	// 检查邮箱是否已存在
	_, err = s.UserDAO.FindByEmail(user.Email)
	if err == nil {
		return errors.New("email already exists")
	}

	// 密码加密
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}
	user.Password = string(hashedPassword)

	// 设置默认状态
	if user.Status == 0 {
		user.Status = 1
	}

	// 创建用户
	return s.UserDAO.Create(user)
}

// Login 用户登录
func (s *UserService) Login(username, password string) (*models.User, error) {
	// 查询用户
	user, err := s.UserDAO.FindByUsername(username)
	if err != nil {
		return nil, errors.New("user not found")
	}

	// 验证密码
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, errors.New("invalid password")
	}

	// 检查用户状态
	if user.Status != 1 {
		return nil, errors.New("user is inactive")
	}

	// 返回用户信息（不包含密码）
	user.Password = ""
	return user, nil
}

// GetUserByID 根据ID获取用户
func (s *UserService) GetUserByID(id uint) (*models.User, error) {
	return s.UserDAO.FindByID(id)
}

// GetUserWithDetails 获取用户详细信息（包含关联数据）
func (s *UserService) GetUserWithDetails(id uint) (*models.User, error) {
	return s.UserDAO.FindWithPreload(id)
}

// UpdateUser 更新用户信息
func (s *UserService) UpdateUser(user *models.User) error {
	// 如果要更新密码，需要加密
	if user.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("failed to hash password: %w", err)
		}
		user.Password = string(hashedPassword)
	}

	return s.UserDAO.Update(user)
}

// UpdateUserStatus 更新用户状态
func (s *UserService) UpdateUserStatus(id uint, status int) error {
	return s.UserDAO.UpdateFields(id, map[string]interface{}{
		"status": status,
	})
}

// DeleteUser 删除用户
func (s *UserService) DeleteUser(id uint) error {
	return s.UserDAO.Delete(id)
}

// GetUserList 获取用户列表
func (s *UserService) GetUserList(page, pageSize int) ([]models.User, int64, error) {
	return s.UserDAO.FindAll(page, pageSize)
}

// SearchUsers 搜索用户
func (s *UserService) SearchUsers(username, email string, status int, page, pageSize int) ([]models.User, int64, error) {
	return s.UserDAO.FindWithConditions(username, email, status, page, pageSize)
}

// CreateUserWithAddress 创建用户及地址
func (s *UserService) CreateUserWithAddress(user *models.User, address *models.Address) error {
	// 密码加密
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}
	user.Password = string(hashedPassword)

	// 使用事务创建用户和地址
	return s.UserDAO.Transaction(user, address)
}

// AssignRoleToUser 为用户分配角色
func (s *UserService) AssignRoleToUser(userID uint, roleIDs []uint) error {
	user, err := s.UserDAO.FindByID(userID)
	if err != nil {
		return err
	}

	// 查询角色
	var roles []models.Role
	for _, roleID := range roleIDs {
		var role models.Role
		if err := s.UserDAO.DB.First(&role, roleID).Error; err != nil {
			continue
		}
		roles = append(roles, role)
	}

	// 更新用户角色
	return s.UserDAO.DB.Model(user).Association("Roles").Replace(roles)
}

// GetUserStatistics 获取用户统计信息
func (s *UserService) GetUserStatistics() (map[string]interface{}, error) {
	total, err := s.UserDAO.Count()
	if err != nil {
		return nil, err
	}

	groupBy, err := s.UserDAO.GroupBy()
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total":  total,
		"status": groupBy,
	}, nil
}
