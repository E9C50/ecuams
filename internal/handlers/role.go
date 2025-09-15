package handlers

import (
	"net/http"
	"strconv"

	"ecuams/internal/services"

	"github.com/gin-gonic/gin"
)

type RoleHandler struct {
	roleService *services.RoleService
}

func NewRoleHandler(roleService *services.RoleService) *RoleHandler {
	return &RoleHandler{
		roleService: roleService,
	}
}

// GetRoles 获取角色列表
func (h *RoleHandler) GetRoles(c *gin.Context) {
	roles, err := h.roleService.GetRoles()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "获取角色列表失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"roles": roles,
	})
}

// CreateRole 创建角色
func (h *RoleHandler) CreateRole(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误: " + err.Error(),
		})
		return
	}

	role, err := h.roleService.CreateRole(req.Name, req.Description)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "角色创建成功",
		"role":    role,
	})
}

// UpdateRole 更新角色
func (h *RoleHandler) UpdateRole(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的角色ID",
		})
		return
	}

	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Status      int    `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误: " + err.Error(),
		})
		return
	}

	role, err := h.roleService.UpdateRole(id, req.Name, req.Description, req.Status)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "角色更新成功",
		"role":    role,
	})
}

// DeleteRole 删除角色
func (h *RoleHandler) DeleteRole(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的角色ID",
		})
		return
	}

	if err := h.roleService.DeleteRole(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "角色删除成功",
	})
}

// AssignPermissions 分配权限
func (h *RoleHandler) AssignPermissions(c *gin.Context) {
	idStr := c.Param("id")
	roleID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的角色ID",
		})
		return
	}

	var req struct {
		PermissionIDs []uint64 `json:"permission_ids" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误: " + err.Error(),
		})
		return
	}

	if err := h.roleService.AssignPermissions(roleID, req.PermissionIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "权限分配成功",
	})
}

// GetPermissions 获取权限列表
func (h *RoleHandler) GetPermissions(c *gin.Context) {
	// 这里应该调用roleService获取权限列表
	// 暂时返回模拟数据
	permissions := []gin.H{
		{
			"id":          1,
			"name":        "user:read",
			"description": "查看用户信息",
			"resource":    "user",
			"action":      "read",
		},
		{
			"id":          2,
			"name":        "user:write",
			"description": "修改用户信息",
			"resource":    "user",
			"action":      "write",
		},
		{
			"id":          3,
			"name":        "role:manage",
			"description": "管理角色",
			"resource":    "role",
			"action":      "manage",
		},
		{
			"id":          4,
			"name":        "client:manage",
			"description": "管理客户端",
			"resource":    "client",
			"action":      "manage",
		},
		{
			"id":          5,
			"name":        "system:admin",
			"description": "系统管理",
			"resource":    "system",
			"action":      "admin",
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"permissions": permissions,
	})
}
