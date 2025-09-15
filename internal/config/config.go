package config

import (
	"os"
	"strconv"
)

type Config struct {
	Environment string
	Port        string
	Database    DatabaseConfig
	Redis       RedisConfig
	JWT         JWTConfig
	OAuth       OAuthConfig
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

type JWTConfig struct {
	Secret     string
	ExpireTime int // 小时
}

type OAuthConfig struct {
	GitHub GitHubConfig
	WeChat WeChatConfig
	QQ     QQConfig
}

type GitHubConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

type WeChatConfig struct {
	AppID       string
	AppSecret   string
	RedirectURL string
}

type QQConfig struct {
	AppID       string
	AppSecret   string
	RedirectURL string
}

func Load() *Config {
	return &Config{
		Environment: getEnv("ENVIRONMENT", "development"),
		Port:        getEnv("PORT", "8070"),
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "3306"),
			User:     getEnv("DB_USER", "root"),
			Password: getEnv("DB_PASSWORD", ""),
			DBName:   getEnv("DB_NAME", "ecuams"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvAsInt("REDIS_DB", 0),
		},
		JWT: JWTConfig{
			Secret:     getEnv("JWT_SECRET", "your-secret-key"),
			ExpireTime: getEnvAsInt("JWT_EXPIRE_TIME", 24),
		},
		OAuth: OAuthConfig{
			GitHub: GitHubConfig{
				ClientID:     getEnv("GITHUB_CLIENT_ID", ""),
				ClientSecret: getEnv("GITHUB_CLIENT_SECRET", ""),
				RedirectURL:  getEnv("GITHUB_REDIRECT_URL", "http://localhost:8070/api/v1/auth/oauth/github/callback"),
			},
			WeChat: WeChatConfig{
				AppID:       getEnv("WECHAT_APP_ID", ""),
				AppSecret:   getEnv("WECHAT_APP_SECRET", ""),
				RedirectURL: getEnv("WECHAT_REDIRECT_URL", "http://localhost:8070/api/v1/auth/oauth/wechat/callback"),
			},
			QQ: QQConfig{
				AppID:       getEnv("QQ_APP_ID", ""),
				AppSecret:   getEnv("QQ_APP_SECRET", ""),
				RedirectURL: getEnv("QQ_REDIRECT_URL", "http://localhost:8070/api/v1/auth/oauth/qq/callback"),
			},
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
