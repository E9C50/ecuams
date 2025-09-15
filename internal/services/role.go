package services

import (
	"errors"
	"fmt"

	"ecuams/internal/models"
	"ecuams/internal/utils"

	"gorm.io/gorm"
)

type RoleService struct {
	db *gorm.DB
}

func NewRoleService(db *gorm.DB) *RoleService {
	return &RoleService{
		db: db,
	}
}

// GetRoles 获取角色列表
func (s *RoleService) GetRoles() ([]models.Role, error) {
	var roles []models.Role
	err := s.db.Find(&roles).Error
	return roles, err
}

// CreateRole 创建角色
func (s *RoleService) CreateRole(name, description string) (*models.Role, error) {
	// 检查角色名是否已存在
	var count int64
	s.db.Model(&models.Role{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		return nil, errors.New("角色名已存在")
	}

	role := &models.Role{
		ID:          utils.GenerateID(),
		Name:        name,
		Description: description,
		Status:      1,
	}

	if err := s.db.Create(role).Error; err != nil {
		return nil, fmt.Errorf("创建角色失败: %w", err)
	}

	return role, nil
}

// UpdateRole 更新角色
func (s *RoleService) UpdateRole(id uint64, name, description string, status int) (*models.Role, error) {
	var role models.Role
	if err := s.db.First(&role, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("角色不存在")
		}
		return nil, fmt.Errorf("查找角色失败: %w", err)
	}

	// 如果更新名称，检查是否与其他角色重名
	if name != "" && name != role.Name {
		var count int64
		s.db.Model(&models.Role{}).Where("name = ? AND id != ?", name, id).Count(&count)
		if count > 0 {
			return nil, errors.New("角色名已存在")
		}
		role.Name = name
	}

	if description != "" {
		role.Description = description
	}
	if status >= 0 {
		role.Status = status
	}

	if err := s.db.Save(&role).Error; err != nil {
		return nil, fmt.Errorf("更新角色失败: %w", err)
	}

	return &role, nil
}

// DeleteRole 删除角色
func (s *RoleService) DeleteRole(id uint64) error {
	// 检查是否有用户使用该角色
	var count int64
	s.db.Model(&models.UserRole{}).Where("role_id = ?", id).Count(&count)
	if count > 0 {
		return errors.New("该角色正在被用户使用，无法删除")
	}

	// 删除角色权限关联
	if err := s.db.Where("role_id = ?", id).Delete(&models.RolePermission{}).Error; err != nil {
		return fmt.Errorf("删除角色权限关联失败: %w", err)
	}

	// 软删除角色
	if err := s.db.Delete(&models.Role{}, id).Error; err != nil {
		return fmt.Errorf("删除角色失败: %w", err)
	}

	return nil
}

// AssignPermissions 分配权限
func (s *RoleService) AssignPermissions(roleID uint64, permissionIDs []uint64) error {
	// 检查角色是否存在
	var role models.Role
	if err := s.db.First(&role, roleID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("角色不存在")
		}
		return fmt.Errorf("查找角色失败: %w", err)
	}

	// 删除现有权限
	if err := s.db.Where("role_id = ?", roleID).Delete(&models.RolePermission{}).Error; err != nil {
		return fmt.Errorf("删除现有权限失败: %w", err)
	}

	// 分配新权限
	for _, permissionID := range permissionIDs {
		rolePermission := &models.RolePermission{
			RoleID:       roleID,
			PermissionID: permissionID,
		}
		if err := s.db.Create(rolePermission).Error; err != nil {
			return fmt.Errorf("分配权限失败: %w", err)
		}
	}

	return nil
}

// GetRolePermissions 获取角色权限
func (s *RoleService) GetRolePermissions(roleID uint64) ([]models.Permission, error) {
	var permissions []models.Permission
	err := s.db.Table("permissions").
		Joins("JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Where("role_permissions.role_id = ?", roleID).
		Find(&permissions).Error
	return permissions, err
}
