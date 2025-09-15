package database

import (
	"fmt"
	"log"

	"ecuams/internal/config"
	"ecuams/internal/models"
	"ecuams/internal/utils"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitDB 初始化数据库连接
func InitDB(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// 自动迁移
	if err := autoMigrate(db); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	// 初始化雪花算法
	if err := utils.InitSnowflake(); err != nil {
		log.Printf("Warning: Failed to initialize snowflake: %v", err)
	}

	// 初始化默认数据
	if err := initDefaultData(db); err != nil {
		log.Printf("Warning: Failed to initialize default data: %v", err)
	}

	return db, nil
}

// InitRedis 初始化Redis连接
func InitRedis(cfg *config.Config) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Host + ":" + cfg.Redis.Port,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	return rdb
}

// autoMigrate 自动迁移数据库表
func autoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.User{},
		&models.Role{},
		&models.Permission{},
		&models.UserRole{},
		&models.RolePermission{},
		&models.OAuthAccount{},
		&models.Client{},
		&models.UserLoginLog{},
	)
}

// initDefaultData 初始化默认数据
func initDefaultData(db *gorm.DB) error {
	// 创建默认角色
	roles := []models.Role{
		{
			ID:          1,
			Name:        "admin",
			Description: "系统管理员",
			Status:      1,
		},
		{
			ID:          2,
			Name:        "user",
			Description: "普通用户",
			Status:      1,
		},
	}

	for _, role := range roles {
		var existingRole models.Role
		if err := db.Where("id = ?", role.ID).First(&existingRole).Error; err != nil {
			if err := db.Create(&role).Error; err != nil {
				return fmt.Errorf("failed to create role %s: %w", role.Name, err)
			}
		}
	}

	// 创建默认权限
	permissions := []models.Permission{
		{ID: 1, Name: "user:read", Description: "查看用户信息", Resource: "user", Action: "read"},
		{ID: 2, Name: "user:write", Description: "修改用户信息", Resource: "user", Action: "write"},
		{ID: 3, Name: "role:manage", Description: "管理角色", Resource: "role", Action: "manage"},
		{ID: 4, Name: "client:manage", Description: "管理客户端", Resource: "client", Action: "manage"},
		{ID: 5, Name: "system:admin", Description: "系统管理", Resource: "system", Action: "admin"},
	}

	for _, permission := range permissions {
		var existingPermission models.Permission
		if err := db.Where("id = ?", permission.ID).First(&existingPermission).Error; err != nil {
			if err := db.Create(&permission).Error; err != nil {
				return fmt.Errorf("failed to create permission %s: %w", permission.Name, err)
			}
		}
	}

	// 为admin角色分配所有权限
	var adminRole models.Role
	if err := db.Where("name = ?", "admin").First(&adminRole).Error; err == nil {
		for _, permission := range permissions {
			var existingRolePermission models.RolePermission
			if err := db.Where("role_id = ? AND permission_id = ?", adminRole.ID, permission.ID).First(&existingRolePermission).Error; err != nil {
				rolePermission := models.RolePermission{
					RoleID:       adminRole.ID,
					PermissionID: permission.ID,
				}
				if err := db.Create(&rolePermission).Error; err != nil {
					return fmt.Errorf("failed to assign permission %s to admin role: %w", permission.Name, err)
				}
			}
		}
	}

	// 创建默认客户端
	clients := []models.Client{
		{
			ID:           1,
			Name:         "UAMS Web",
			ClientID:     "uams-web",
			ClientSecret: "uams-web-secret",
			RedirectURI:  "http://localhost:8070/dashboard",
			Description:  "UAMS Web客户端",
			Status:       1,
		},
	}

	for _, client := range clients {
		var existingClient models.Client
		if err := db.Where("id = ?", client.ID).First(&existingClient).Error; err != nil {
			if err := db.Create(&client).Error; err != nil {
				return fmt.Errorf("failed to create client %s: %w", client.Name, err)
			}
		}
	}

	return nil
}
