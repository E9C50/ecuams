package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"ecuams/internal/config"
	"ecuams/internal/models"
	"ecuams/internal/utils"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
)

type OAuthService struct {
	config      *config.Config
	userService *UserService
}

type OAuthUserInfo struct {
	ID       string `json:"id"`
	Username string `json:"login"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Avatar   string `json:"avatar_url"`
}

func NewOAuthService(config *config.Config) *OAuthService {
	return &OAuthService{
		config: config,
	}
}

// SetUserService 设置用户服务（避免循环依赖）
func (s *OAuthService) SetUserService(userService *UserService) {
	s.userService = userService
}

// GetAuthURL 获取第三方登录URL
func (s *OAuthService) GetAuthURL(provider string) (string, error) {
	switch provider {
	case "github":
		return s.getGitHubAuthURL()
	case "wechat":
		return s.getWeChatAuthURL()
	case "qq":
		return s.getQQAuthURL()
	default:
		return "", errors.New("不支持的登录方式")
	}
}

// HandleCallback 处理第三方登录回调
func (s *OAuthService) HandleCallback(provider, code, state string) (*models.User, error) {
	switch provider {
	case "github":
		return s.handleGitHubCallback(code, state)
	case "wechat":
		return s.handleWeChatCallback(code, state)
	case "qq":
		return s.handleQQCallback(code, state)
	default:
		return nil, errors.New("不支持的登录方式")
	}
}

// getGitHubAuthURL 获取GitHub登录URL
func (s *OAuthService) getGitHubAuthURL() (string, error) {
	if s.config.OAuth.GitHub.ClientID == "" {
		return "", errors.New("GitHub OAuth未配置")
	}

	config := &oauth2.Config{
		ClientID:     s.config.OAuth.GitHub.ClientID,
		ClientSecret: s.config.OAuth.GitHub.ClientSecret,
		RedirectURL:  s.config.OAuth.GitHub.RedirectURL,
		Scopes:       []string{"user:email"},
		Endpoint:     github.Endpoint,
	}

	authURL := config.AuthCodeURL("state", oauth2.AccessTypeOnline)
	return authURL, nil
}

// handleGitHubCallback 处理GitHub登录回调
func (s *OAuthService) handleGitHubCallback(code, state string) (*models.User, error) {
	if s.config.OAuth.GitHub.ClientID == "" {
		return nil, errors.New("GitHub OAuth未配置")
	}

	config := &oauth2.Config{
		ClientID:     s.config.OAuth.GitHub.ClientID,
		ClientSecret: s.config.OAuth.GitHub.ClientSecret,
		RedirectURL:  s.config.OAuth.GitHub.RedirectURL,
		Endpoint:     github.Endpoint,
	}

	// 获取访问令牌
	token, err := config.Exchange(context.Background(), code)
	if err != nil {
		return nil, fmt.Errorf("获取访问令牌失败: %w", err)
	}

	// 获取用户信息
	client := config.Client(context.Background(), token)
	resp, err := client.Get("https://api.github.com/user")
	if err != nil {
		return nil, fmt.Errorf("获取用户信息失败: %w", err)
	}
	defer resp.Body.Close()

	var userInfo OAuthUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, fmt.Errorf("解析用户信息失败: %w", err)
	}

	// 查找或创建用户
	return s.findOrCreateOAuthUser("github", userInfo.ID, &userInfo)
}

// getWeChatAuthURL 获取微信登录URL
func (s *OAuthService) getWeChatAuthURL() (string, error) {
	if s.config.OAuth.WeChat.AppID == "" {
		return "", errors.New("微信OAuth未配置")
	}

	params := url.Values{}
	params.Set("appid", s.config.OAuth.WeChat.AppID)
	params.Set("redirect_uri", s.config.OAuth.WeChat.RedirectURL)
	params.Set("response_type", "code")
	params.Set("scope", "snsapi_userinfo")
	params.Set("state", "state")

	authURL := "https://open.weixin.qq.com/connect/oauth2/authorize?" + params.Encode() + "#wechat_redirect"
	return authURL, nil
}

// handleWeChatCallback 处理微信登录回调
func (s *OAuthService) handleWeChatCallback(code, state string) (*models.User, error) {
	// TODO: 实现微信登录逻辑
	return nil, errors.New("微信登录暂未实现")
}

// getQQAuthURL 获取QQ登录URL
func (s *OAuthService) getQQAuthURL() (string, error) {
	if s.config.OAuth.QQ.AppID == "" {
		return "", errors.New("QQ OAuth未配置")
	}

	params := url.Values{}
	params.Set("response_type", "code")
	params.Set("client_id", s.config.OAuth.QQ.AppID)
	params.Set("redirect_uri", s.config.OAuth.QQ.RedirectURL)
	params.Set("state", "state")
	params.Set("scope", "get_user_info")

	authURL := "https://graph.qq.com/oauth2.0/authorize?" + params.Encode()
	return authURL, nil
}

// handleQQCallback 处理QQ登录回调
func (s *OAuthService) handleQQCallback(code, state string) (*models.User, error) {
	// TODO: 实现QQ登录逻辑
	return nil, errors.New("QQ登录暂未实现")
}

// findOrCreateOAuthUser 查找或创建OAuth用户
func (s *OAuthService) findOrCreateOAuthUser(provider, providerID string, userInfo *OAuthUserInfo) (*models.User, error) {
	// 查找现有的OAuth账户
	oauthAccount, err := s.userService.GetOAuthAccount(provider, providerID)
	if err == nil {
		// 用户已存在，更新最后登录时间
		s.userService.UpdateUserLastLogin(oauthAccount.UserID)
		return s.userService.GetUserByID(oauthAccount.UserID)
	}

	// 用户不存在，创建新用户
	// 生成用户名
	username := s.generateUsername(userInfo.Username, userInfo.Email)

	// 创建用户
	user := &models.User{
		ID:       utils.GenerateUserID(),
		Username: username,
		Email:    userInfo.Email,
		Nickname: userInfo.Name,
		Avatar:   userInfo.Avatar,
		Password: "", // OAuth用户不需要密码
		Status:   1,
	}

	if err := s.userService.CreateUser(user); err != nil {
		return nil, fmt.Errorf("创建用户失败: %w", err)
	}

	// 分配默认角色
	if err := s.userService.AssignRole(user.ID, 2); err != nil { // 2是普通用户角色ID
		return nil, fmt.Errorf("分配角色失败: %w", err)
	}

	// 创建OAuth账户关联
	oauthAccount = &models.OAuthAccount{
		UserID:       user.ID,
		Provider:     provider,
		ProviderID:   providerID,
		ProviderData: s.serializeUserInfo(userInfo),
	}

	if err := s.userService.CreateOAuthAccount(oauthAccount); err != nil {
		return nil, fmt.Errorf("创建OAuth账户关联失败: %w", err)
	}

	return user, nil
}

// generateUsername 生成用户名
func (s *OAuthService) generateUsername(providerUsername, email string) string {
	username := providerUsername
	if username == "" && email != "" {
		username = strings.Split(email, "@")[0]
	}
	if username == "" {
		username = "user" + fmt.Sprintf("%d", utils.GenerateID())
	}

	// 确保用户名唯一
	originalUsername := username
	counter := 1
	for s.userService.UsernameExists(username) {
		username = originalUsername + fmt.Sprintf("%d", counter)
		counter++
	}

	return username
}

// serializeUserInfo 序列化用户信息
func (s *OAuthService) serializeUserInfo(userInfo *OAuthUserInfo) string {
	data, _ := json.Marshal(userInfo)
	return string(data)
}
