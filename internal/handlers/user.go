package handlers

import (
	"net/http"
	"strconv"

	"ecuams/internal/services"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// GetProfile 获取用户资料
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")
	user, err := h.userService.GetUserByID(userID.(uint64))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "用户不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":            user.ID,
			"username":      user.Username,
			"email":         user.Email,
			"phone":         user.Phone,
			"nickname":      user.Nickname,
			"avatar":        user.Avatar,
			"status":        user.Status,
			"last_login_at": user.LastLoginAt,
			"created_at":    user.CreatedAt,
		},
	})
}

// UpdateProfile 更新用户资料
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")
	user, err := h.userService.GetUserByID(userID.(uint64))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "用户不存在",
		})
		return
	}

	var req struct {
		Nickname string `json:"nickname"`
		Avatar   string `json:"avatar"`
		Phone    string `json:"phone"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 更新用户信息
	if req.Nickname != "" {
		user.Nickname = req.Nickname
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}
	if req.Phone != "" {
		// 检查手机号是否已被其他用户使用
		if h.userService.PhoneExists(req.Phone) && user.Phone != req.Phone {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "手机号已被使用",
			})
			return
		}
		user.Phone = req.Phone
	}

	if err := h.userService.UpdateUser(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "更新失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "更新成功",
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
			"phone":    user.Phone,
			"nickname": user.Nickname,
			"avatar":   user.Avatar,
		},
	})
}

// ChangePassword 修改密码
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID, _ := c.Get("user_id")
	user, err := h.userService.GetUserByID(userID.(uint64))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "用户不存在",
		})
		return
	}

	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=6"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 验证旧密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "原密码错误",
		})
		return
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "密码加密失败",
		})
		return
	}

	user.Password = string(hashedPassword)
	if err := h.userService.UpdateUser(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "密码修改失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "密码修改成功",
	})
}

// GetUsers 获取用户列表
func (h *UserHandler) GetUsers(c *gin.Context) {
	// 获取查询参数
	page := c.DefaultQuery("page", "1")
	pageSize := c.DefaultQuery("page_size", "20")
	//username := c.Query("username")
	//email := c.Query("email")
	//status := c.Query("status")

	// 这里应该调用userService的方法获取用户列表
	// 暂时返回模拟数据
	users := []gin.H{
		{
			"id":            1,
			"username":      "admin",
			"nickname":      "管理员",
			"email":         "admin@example.com",
			"phone":         "13800138000",
			"avatar":        nil,
			"status":        1,
			"roles":         []gin.H{{"id": 1, "name": "admin", "description": "系统管理员"}},
			"last_login_at": "2024-01-01 12:00:00",
			"created_at":    "2024-01-01 00:00:00",
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"users":     users,
		"total":     1,
		"page":      page,
		"page_size": pageSize,
	})
}

// CreateUser 创建用户
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
		Nickname string `json:"nickname"`
		Phone    string `json:"phone"`
		Status   int    `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 这里应该调用userService创建用户
	// 暂时返回成功响应
	c.JSON(http.StatusCreated, gin.H{
		"message": "用户创建成功",
		"user": gin.H{
			"username": req.Username,
			"email":    req.Email,
			"nickname": req.Nickname,
			"phone":    req.Phone,
			"status":   req.Status,
		},
	})
}

// UpdateUser 更新用户
func (h *UserHandler) UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的用户ID",
		})
		return
	}

	var req struct {
		Nickname string `json:"nickname"`
		Email    string `json:"email"`
		Phone    string `json:"phone"`
		Status   int    `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 这里应该调用userService更新用户
	// 暂时返回成功响应
	c.JSON(http.StatusOK, gin.H{
		"message": "用户更新成功",
		"user": gin.H{
			"id":       id,
			"nickname": req.Nickname,
			"email":    req.Email,
			"phone":    req.Phone,
			"status":   req.Status,
		},
	})
}

// DeleteUser 删除用户
func (h *UserHandler) DeleteUser(c *gin.Context) {
	//idStr := c.Param("id")
	//id, err := strconv.ParseUint(idStr, 10, 64)
	//if err != nil {
	//	c.JSON(http.StatusBadRequest, gin.H{
	//		"error": "无效的用户ID",
	//	})
	//	return
	//}

	// 这里应该调用userService删除用户
	// 暂时返回成功响应
	c.JSON(http.StatusOK, gin.H{
		"message": "用户删除成功",
	})
}

// AssignRoles 分配角色
func (h *UserHandler) AssignRoles(c *gin.Context) {
	//idStr := c.Param("id")
	//id, err := strconv.ParseUint(idStr, 10, 64)
	//if err != nil {
	//	c.JSON(http.StatusBadRequest, gin.H{
	//		"error": "无效的用户ID",
	//	})
	//	return
	//}

	var req struct {
		RoleIDs []uint64 `json:"role_ids" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 这里应该调用userService分配角色
	// 暂时返回成功响应
	c.JSON(http.StatusOK, gin.H{
		"message": "角色分配成功",
	})
}

// GetLoginLogs 获取登录日志
func (h *UserHandler) GetLoginLogs(c *gin.Context) {
	// 获取查询参数
	page := c.DefaultQuery("page", "1")
	pageSize := c.DefaultQuery("page_size", "20")
	//username := c.Query("username")
	//clientID := c.Query("client_id")
	//loginType := c.Query("login_type")

	// 这里应该调用userService获取登录日志
	// 暂时返回模拟数据
	logs := []gin.H{
		{
			"id":         1,
			"user":       gin.H{"id": 1, "username": "admin", "avatar": nil},
			"client_id":  "uams-web",
			"ip":         "192.168.1.100",
			"user_agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
			"login_type": "password",
			"created_at": "2024-01-01 12:00:00",
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"logs":      logs,
		"total":     1,
		"page":      page,
		"page_size": pageSize,
	})
}

// ExportLogs 导出日志
func (h *UserHandler) ExportLogs(c *gin.Context) {
	// 这里应该实现日志导出功能
	// 暂时返回成功响应
	c.JSON(http.StatusOK, gin.H{
		"message": "日志导出成功",
	})
}

// CleanLogs 清理日志
func (h *UserHandler) CleanLogs(c *gin.Context) {
	var req struct {
		Days int `json:"days" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 这里应该调用userService清理日志
	// 暂时返回成功响应
	c.JSON(http.StatusOK, gin.H{
		"message": "日志清理成功",
	})
}
