package services

import (
	"context"
	"time"

	"ecuams/internal/models"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type UserService struct {
	db    *gorm.DB
	redis *redis.Client
	ctx   context.Context
}

func NewUserService(db *gorm.DB, redis *redis.Client) *UserService {
	return &UserService{
		db:    db,
		redis: redis,
		ctx:   context.Background(),
	}
}

// CreateUser 创建用户
func (s *UserService) CreateUser(user *models.User) error {
	return s.db.Create(user).Error
}

// GetUserByID 根据ID获取用户
func (s *UserService) GetUserByID(id uint64) (*models.User, error) {
	var user models.User
	err := s.db.Preload("UserRoles.Role").Preload("OAuthAccounts").First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByUsername 根据用户名获取用户
func (s *UserService) GetUserByUsername(username string) (*models.User, error) {
	var user models.User
	err := s.db.Preload("UserRoles.Role").Preload("OAuthAccounts").Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByEmail 根据邮箱获取用户
func (s *UserService) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := s.db.Preload("UserRoles.Role").Preload("OAuthAccounts").Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByPhone 根据手机号获取用户
func (s *UserService) GetUserByPhone(phone string) (*models.User, error) {
	var user models.User
	err := s.db.Preload("UserRoles.Role").Preload("OAuthAccounts").Where("phone = ?", phone).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser 更新用户
func (s *UserService) UpdateUser(user *models.User) error {
	return s.db.Save(user).Error
}

// UsernameExists 检查用户名是否存在
func (s *UserService) UsernameExists(username string) bool {
	var count int64
	s.db.Model(&models.User{}).Where("username = ?", username).Count(&count)
	return count > 0
}

// EmailExists 检查邮箱是否存在
func (s *UserService) EmailExists(email string) bool {
	var count int64
	s.db.Model(&models.User{}).Where("email = ?", email).Count(&count)
	return count > 0
}

// PhoneExists 检查手机号是否存在
func (s *UserService) PhoneExists(phone string) bool {
	var count int64
	s.db.Model(&models.User{}).Where("phone = ?", phone).Count(&count)
	return count > 0
}

// AssignRole 分配角色
func (s *UserService) AssignRole(userID, roleID uint64) error {
	// 检查是否已经分配了该角色
	var count int64
	s.db.Model(&models.UserRole{}).Where("user_id = ? AND role_id = ?", userID, roleID).Count(&count)
	if count > 0 {
		return nil // 已经分配了该角色
	}

	userRole := &models.UserRole{
		UserID: userID,
		RoleID: roleID,
	}
	return s.db.Create(userRole).Error
}

// RemoveRole 移除角色
func (s *UserService) RemoveRole(userID, roleID uint64) error {
	return s.db.Where("user_id = ? AND role_id = ?", userID, roleID).Delete(&models.UserRole{}).Error
}

// GetUserRoles 获取用户角色
func (s *UserService) GetUserRoles(userID uint64) ([]models.Role, error) {
	var roles []models.Role
	err := s.db.Table("roles").
		Joins("JOIN user_roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ?", userID).
		Find(&roles).Error
	return roles, err
}

// GetUserPermissions 获取用户权限
func (s *UserService) GetUserPermissions(userID uint64) ([]models.Permission, error) {
	var permissions []models.Permission
	err := s.db.Table("permissions").
		Joins("JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Joins("JOIN user_roles ON role_permissions.role_id = user_roles.role_id").
		Where("user_roles.user_id = ?", userID).
		Find(&permissions).Error
	return permissions, err
}

// HasPermission 检查用户是否有指定权限
func (s *UserService) HasPermission(userID uint64, permission string) bool {
	var count int64
	err := s.db.Table("permissions").
		Joins("JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Joins("JOIN user_roles ON role_permissions.role_id = user_roles.role_id").
		Where("user_roles.user_id = ? AND permissions.name = ?", userID, permission).
		Count(&count).Error
	return err == nil && count > 0
}

// LogUserLogin 记录用户登录日志
func (s *UserService) LogUserLogin(userID uint64, clientID, ip, userAgent, loginType string) error {
	log := &models.UserLoginLog{
		UserID:    userID,
		ClientID:  clientID,
		IP:        ip,
		UserAgent: userAgent,
		LoginType: loginType,
	}
	return s.db.Create(log).Error
}

// CreateOAuthAccount 创建第三方账户关联
func (s *UserService) CreateOAuthAccount(oauthAccount *models.OAuthAccount) error {
	return s.db.Create(oauthAccount).Error
}

// GetOAuthAccount 获取第三方账户
func (s *UserService) GetOAuthAccount(provider, providerID string) (*models.OAuthAccount, error) {
	var oauthAccount models.OAuthAccount
	err := s.db.Preload("User").Where("provider = ? AND provider_id = ?", provider, providerID).First(&oauthAccount).Error
	if err != nil {
		return nil, err
	}
	return &oauthAccount, nil
}

// UpdateUserLastLogin 更新用户最后登录时间
func (s *UserService) UpdateUserLastLogin(userID uint64) error {
	now := time.Now()
	return s.db.Model(&models.User{}).Where("id = ?", userID).Update("last_login_at", now).Error
}
