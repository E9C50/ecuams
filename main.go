package main

import (
	"ecuams/internal/config"
	"ecuams/internal/database"
	"ecuams/internal/handlers"
	"ecuams/internal/middleware"
	"ecuams/internal/services"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 初始化数据库
	db, err := database.InitDB(cfg)
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// 初始化Redis
	rdb := database.InitRedis(cfg)

	// 初始化服务
	userService := services.NewUserService(db, rdb)
	authService := services.NewAuthService(userService, cfg)
	oauthService := services.NewOAuthService(cfg)
	oauthService.SetUserService(userService) // 设置用户服务避免循环依赖
	roleService := services.NewRoleService(db)
	clientService := services.NewClientService(db)

	// 初始化处理器
	authHandler := handlers.NewAuthHandler(authService, oauthService)
	userHandler := handlers.NewUserHandler(userService)
	roleHandler := handlers.NewRoleHandler(roleService)
	clientHandler := handlers.NewClientHandler(clientService)

	// 设置Gin模式
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建路由
	r := gin.Default()

	// 中间件
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())

	// 路由组
	api := r.Group("/api/v1")
	{
		// 认证相关路由
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/logout", middleware.AuthRequired(authService), authHandler.Logout)
			auth.POST("/refresh", authHandler.RefreshToken)
			auth.POST("/forgot-password", authHandler.ForgotPassword)
			auth.POST("/reset-password", authHandler.ResetPassword)

			// 第三方登录
			auth.GET("/oauth/:provider", authHandler.OAuthLogin)
			auth.GET("/oauth/:provider/callback", authHandler.OAuthCallback)
		}

		// 用户相关路由
		users := api.Group("/users")
		users.Use(middleware.AuthRequired(authService))
		{
			users.GET("/profile", userHandler.GetProfile)
			users.PUT("/profile", userHandler.UpdateProfile)
			users.POST("/change-password", userHandler.ChangePassword)
		}

		// 角色权限相关路由
		roles := api.Group("/roles")
		roles.Use(middleware.AuthRequired(authService))
		roles.Use(middleware.RequirePermission("role:manage"))
		{
			roles.GET("/", roleHandler.GetRoles)
			roles.POST("/", roleHandler.CreateRole)
			roles.PUT("/:id", roleHandler.UpdateRole)
			roles.DELETE("/:id", roleHandler.DeleteRole)
			roles.POST("/:id/permissions", roleHandler.AssignPermissions)
		}

		// 客户端管理路由
		clients := api.Group("/clients")
		clients.Use(middleware.AuthRequired(authService))
		clients.Use(middleware.RequirePermission("client:manage"))
		{
			clients.GET("/", clientHandler.GetClients)
			clients.POST("/", clientHandler.CreateClient)
			clients.PUT("/:id", clientHandler.UpdateClient)
			clients.DELETE("/:id", clientHandler.DeleteClient)
		}

		// 用户管理路由
		users = api.Group("/users")
		users.Use(middleware.AuthRequired(authService))
		{
			users.GET("/", userHandler.GetUsers)
			users.POST("/", userHandler.CreateUser)
			users.PUT("/:id", userHandler.UpdateUser)
			users.DELETE("/:id", userHandler.DeleteUser)
			users.POST("/:id/roles", userHandler.AssignRoles)
		}

		// 权限管理路由
		permissions := api.Group("/permissions")
		permissions.Use(middleware.AuthRequired(authService))
		permissions.Use(middleware.RequirePermission("role:manage"))
		{
			permissions.GET("/", roleHandler.GetPermissions)
		}

		// 日志管理路由
		logs := api.Group("/logs")
		logs.Use(middleware.AuthRequired(authService))
		logs.Use(middleware.RequirePermission("system:admin"))
		{
			logs.GET("/login", userHandler.GetLoginLogs)
			logs.GET("/export", userHandler.ExportLogs)
			logs.DELETE("/clean", userHandler.CleanLogs)
		}
	}

	// Vue SPA 路由 - 所有前端路由都返回 index.html
	r.GET("/", func(c *gin.Context) {
		c.File("web/dist/index.html")
	})
	r.GET("/login", func(c *gin.Context) {
		c.File("web/dist/index.html")
	})
	r.GET("/register", func(c *gin.Context) {
		c.File("web/dist/index.html")
	})
	r.GET("/dashboard", func(c *gin.Context) {
		c.File("web/dist/index.html")
	})
	r.GET("/dashboard/*path", func(c *gin.Context) {
		c.File("web/dist/index.html")
	})
	r.GET("/oauth/callback", func(c *gin.Context) {
		c.File("web/dist/index.html")
	})

	// 静态文件服务 - Vue 构建后的文件
	r.Static("/assets", "./web/dist/assets")
	r.Static("/static", "./web/dist/static")

	// 启动服务器
	log.Printf("Server starting on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
