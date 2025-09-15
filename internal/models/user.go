package models

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID          uint64         `json:"id" gorm:"primaryKey"`
	Username    string         `json:"username" gorm:"uniqueIndex;size:50;not null"`
	Email       string         `json:"email" gorm:"uniqueIndex;size:100"`
	Phone       string         `json:"phone" gorm:"uniqueIndex;size:20"`
	Password    string         `json:"-" gorm:"size:255;not null"`
	Nickname    string         `json:"nickname" gorm:"size:50"`
	Avatar      string         `json:"avatar" gorm:"size:255"`
	Status      int            `json:"status" gorm:"default:1"` // 1:正常 0:禁用
	LastLoginAt *time.Time     `json:"last_login_at"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	UserRoles     []UserRole     `json:"user_roles" gorm:"foreignKey:UserID"`
	OAuthAccounts []OAuthAccount `json:"oauth_accounts" gorm:"foreignKey:UserID"`
}

// Role 角色模型
type Role struct {
	ID          uint64         `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"uniqueIndex;size:50;not null"`
	Description string         `json:"description" gorm:"size:255"`
	Status      int            `json:"status" gorm:"default:1"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	UserRoles       []UserRole       `json:"user_roles" gorm:"foreignKey:RoleID"`
	RolePermissions []RolePermission `json:"role_permissions" gorm:"foreignKey:RoleID"`
}

// Permission 权限模型
type Permission struct {
	ID          uint64         `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"uniqueIndex;size:100;not null"`
	Description string         `json:"description" gorm:"size:255"`
	Resource    string         `json:"resource" gorm:"size:50;not null"` // 资源类型
	Action      string         `json:"action" gorm:"size:50;not null"`   // 操作类型
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	RolePermissions []RolePermission `json:"role_permissions" gorm:"foreignKey:PermissionID"`
}

// UserRole 用户角色关联表
type UserRole struct {
	ID        uint64    `json:"id" gorm:"primaryKey"`
	UserID    uint64    `json:"user_id" gorm:"not null"`
	RoleID    uint64    `json:"role_id" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`

	// 关联
	User User `json:"user" gorm:"foreignKey:UserID"`
	Role Role `json:"role" gorm:"foreignKey:RoleID"`
}

// RolePermission 角色权限关联表
type RolePermission struct {
	ID           uint64 `json:"id" gorm:"primaryKey"`
	RoleID       uint64 `json:"role_id" gorm:"not null"`
	PermissionID uint64 `json:"permission_id" gorm:"not null"`

	// 关联
	Role       Role       `json:"role" gorm:"foreignKey:RoleID"`
	Permission Permission `json:"permission" gorm:"foreignKey:PermissionID"`
}

// OAuthAccount 第三方账户关联表
type OAuthAccount struct {
	ID           uint64    `json:"id" gorm:"primaryKey"`
	UserID       uint64    `json:"user_id" gorm:"not null"`
	Provider     string    `json:"provider" gorm:"size:20;not null"` // github, wechat, qq
	ProviderID   string    `json:"provider_id" gorm:"size:100;not null"`
	ProviderData string    `json:"provider_data" gorm:"type:text"` // 存储第三方平台返回的额外数据
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	// 关联
	User User `json:"user" gorm:"foreignKey:UserID"`
}

// Client 客户端模型
type Client struct {
	ID           uint64         `json:"id" gorm:"primaryKey"`
	Name         string         `json:"name" gorm:"size:100;not null"`
	ClientID     string         `json:"client_id" gorm:"uniqueIndex;size:100;not null"`
	ClientSecret string         `json:"-" gorm:"size:255;not null"`
	RedirectURI  string         `json:"redirect_uri" gorm:"size:255"`
	Description  string         `json:"description" gorm:"size:255"`
	Status       int            `json:"status" gorm:"default:1"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

// UserLoginLog 用户登录日志
type UserLoginLog struct {
	ID        uint64    `json:"id" gorm:"primaryKey"`
	UserID    uint64    `json:"user_id" gorm:"not null"`
	ClientID  string    `json:"client_id" gorm:"size:100"`
	IP        string    `json:"ip" gorm:"size:45"`
	UserAgent string    `json:"user_agent" gorm:"size:500"`
	LoginType string    `json:"login_type" gorm:"size:20"` // password, oauth
	CreatedAt time.Time `json:"created_at"`

	// 关联
	User User `json:"user" gorm:"foreignKey:UserID"`
}
