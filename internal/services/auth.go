package services

import (
	"errors"
	"fmt"
	"time"

	"ecuams/internal/config"
	"ecuams/internal/models"
	"ecuams/internal/utils"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	userService *UserService
	config      *config.Config
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	ClientID string `json:"client_id"`
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Nickname string `json:"nickname"`
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

type Claims struct {
	UserID   uint64 `json:"user_id"`
	Username string `json:"username"`
	ClientID string `json:"client_id"`
	jwt.RegisteredClaims
}

func NewAuthService(userService *UserService, config *config.Config) *AuthService {
	return &AuthService{
		userService: userService,
		config:      config,
	}
}

// Register 用户注册
func (s *AuthService) Register(req *RegisterRequest) (*models.User, error) {
	// 检查用户名是否已存在
	if s.userService.UsernameExists(req.Username) {
		return nil, errors.New("用户名已存在")
	}

	// 检查邮箱是否已存在
	if s.userService.EmailExists(req.Email) {
		return nil, errors.New("邮箱已存在")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}

	// 创建用户
	user := &models.User{
		ID:       utils.GenerateUserID(),
		Username: req.Username,
		Email:    req.Email,
		Password: string(hashedPassword),
		Nickname: req.Nickname,
		Status:   1,
	}

	if err := s.userService.CreateUser(user); err != nil {
		return nil, fmt.Errorf("创建用户失败: %w", err)
	}

	// 分配默认角色
	if err := s.userService.AssignRole(user.ID, 2); err != nil { // 2是普通用户角色ID
		return nil, fmt.Errorf("分配角色失败: %w", err)
	}

	return user, nil
}

// Login 用户登录
func (s *AuthService) Login(req *LoginRequest) (*TokenResponse, error) {
	// 查找用户
	user, err := s.userService.GetUserByUsername(req.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户名或密码错误")
		}
		return nil, fmt.Errorf("查找用户失败: %w", err)
	}

	// 检查用户状态
	if user.Status != 1 {
		return nil, errors.New("账户已被禁用")
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 生成JWT令牌
	accessToken, refreshToken, err := s.generateTokens(user.ID, user.Username, req.ClientID)
	if err != nil {
		return nil, fmt.Errorf("生成令牌失败: %w", err)
	}

	// 更新最后登录时间
	now := time.Now()
	user.LastLoginAt = &now
	s.userService.UpdateUser(user)

	// 记录登录日志
	s.userService.LogUserLogin(user.ID, req.ClientID, "", "", "password")

	return &TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.config.JWT.ExpireTime * 3600), // 转换为秒
		TokenType:    "Bearer",
	}, nil
}

// RefreshToken 刷新令牌
func (s *AuthService) RefreshToken(refreshToken string) (*TokenResponse, error) {
	// 验证刷新令牌
	claims, err := s.validateToken(refreshToken)
	if err != nil {
		return nil, errors.New("无效的刷新令牌")
	}

	// 检查刷新令牌是否在Redis中存在
	key := fmt.Sprintf("refresh_token:%d", claims.UserID)
	exists, err := s.userService.redis.Exists(s.userService.ctx, key).Result()
	if err != nil || exists == 0 {
		return nil, errors.New("刷新令牌已过期")
	}

	// 获取用户信息
	user, err := s.userService.GetUserByID(claims.UserID)
	if err != nil {
		return nil, errors.New("用户不存在")
	}

	// 检查用户状态
	if user.Status != 1 {
		return nil, errors.New("账户已被禁用")
	}

	// 生成新的令牌
	accessToken, newRefreshToken, err := s.generateTokens(user.ID, user.Username, claims.ClientID)
	if err != nil {
		return nil, fmt.Errorf("生成令牌失败: %w", err)
	}

	return &TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    int64(s.config.JWT.ExpireTime * 3600),
		TokenType:    "Bearer",
	}, nil
}

// Logout 用户登出
func (s *AuthService) Logout(userID uint64) error {
	// 删除Redis中的刷新令牌
	key := fmt.Sprintf("refresh_token:%d", userID)
	return s.userService.redis.Del(s.userService.ctx, key).Err()
}

// ValidateToken 验证访问令牌
func (s *AuthService) ValidateToken(tokenString string) (*Claims, error) {
	return s.validateToken(tokenString)
}

// GenerateTokens 生成访问令牌和刷新令牌（公开方法）
func (s *AuthService) GenerateTokens(userID uint64, username, clientID string) (string, string, error) {
	return s.generateTokens(userID, username, clientID)
}

// generateTokens 生成访问令牌和刷新令牌
func (s *AuthService) generateTokens(userID uint64, username, clientID string) (string, string, error) {
	now := time.Now()
	expiresAt := now.Add(time.Duration(s.config.JWT.ExpireTime) * time.Hour)

	// 生成访问令牌
	accessClaims := &Claims{
		UserID:   userID,
		Username: username,
		ClientID: clientID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "ecuams",
			Subject:   fmt.Sprintf("%d", userID),
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenString, err := accessToken.SignedString([]byte(s.config.JWT.Secret))
	if err != nil {
		return "", "", err
	}

	// 生成刷新令牌
	refreshClaims := &Claims{
		UserID:   userID,
		Username: username,
		ClientID: clientID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)), // 7天
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "ecuams",
			Subject:   fmt.Sprintf("%d", userID),
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString([]byte(s.config.JWT.Secret))
	if err != nil {
		return "", "", err
	}

	// 将刷新令牌存储到Redis
	key := fmt.Sprintf("refresh_token:%d", userID)
	s.userService.redis.Set(s.userService.ctx, key, refreshTokenString, 7*24*time.Hour)

	return accessTokenString, refreshTokenString, nil
}

// validateToken 验证令牌
func (s *AuthService) validateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.config.JWT.Secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}
