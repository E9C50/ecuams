package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"

	"ecuams/internal/models"
	"ecuams/internal/utils"

	"gorm.io/gorm"
)

type ClientService struct {
	db *gorm.DB
}

func NewClientService(db *gorm.DB) *ClientService {
	return &ClientService{
		db: db,
	}
}

// GetClients 获取客户端列表
func (s *ClientService) GetClients() ([]models.Client, error) {
	var clients []models.Client
	err := s.db.Find(&clients).Error
	return clients, err
}

// CreateClient 创建客户端
func (s *ClientService) CreateClient(name, redirectURI, description string) (*models.Client, error) {
	// 生成客户端ID和密钥
	clientID := s.generateClientID()
	clientSecret := s.generateClientSecret()

	client := &models.Client{
		ID:           utils.GenerateID(),
		Name:         name,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURI:  redirectURI,
		Description:  description,
		Status:       1,
	}

	if err := s.db.Create(client).Error; err != nil {
		return nil, fmt.Errorf("创建客户端失败: %w", err)
	}

	return client, nil
}

// UpdateClient 更新客户端
func (s *ClientService) UpdateClient(id uint64, name, redirectURI, description string, status int) (*models.Client, error) {
	var client models.Client
	if err := s.db.First(&client, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("客户端不存在")
		}
		return nil, fmt.Errorf("查找客户端失败: %w", err)
	}

	if name != "" {
		client.Name = name
	}
	if redirectURI != "" {
		client.RedirectURI = redirectURI
	}
	if description != "" {
		client.Description = description
	}
	if status >= 0 {
		client.Status = status
	}

	if err := s.db.Save(&client).Error; err != nil {
		return nil, fmt.Errorf("更新客户端失败: %w", err)
	}

	return &client, nil
}

// DeleteClient 删除客户端
func (s *ClientService) DeleteClient(id uint64) error {
	// 软删除客户端
	if err := s.db.Delete(&models.Client{}, id).Error; err != nil {
		return fmt.Errorf("删除客户端失败: %w", err)
	}

	return nil
}

// ValidateClient 验证客户端
func (s *ClientService) ValidateClient(clientID, clientSecret string) (*models.Client, error) {
	var client models.Client
	err := s.db.Where("client_id = ? AND client_secret = ? AND status = 1", clientID, clientSecret).First(&client).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("无效的客户端")
		}
		return nil, fmt.Errorf("验证客户端失败: %w", err)
	}

	return &client, nil
}

// generateClientID 生成客户端ID
func (s *ClientService) generateClientID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// generateClientSecret 生成客户端密钥
func (s *ClientService) generateClientSecret() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
