package handlers

import (
	"net/http"
	"strconv"

	"ecuams/internal/services"

	"github.com/gin-gonic/gin"
)

type ClientHandler struct {
	clientService *services.ClientService
}

func NewClientHandler(clientService *services.ClientService) *ClientHandler {
	return &ClientHandler{
		clientService: clientService,
	}
}

// GetClients 获取客户端列表
func (h *ClientHandler) GetClients(c *gin.Context) {
	clients, err := h.clientService.GetClients()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "获取客户端列表失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"clients": clients,
	})
}

// CreateClient 创建客户端
func (h *ClientHandler) CreateClient(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required"`
		RedirectURI string `json:"redirect_uri"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误: " + err.Error(),
		})
		return
	}

	client, err := h.clientService.CreateClient(req.Name, req.RedirectURI, req.Description)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "客户端创建成功",
		"client":  client,
	})
}

// UpdateClient 更新客户端
func (h *ClientHandler) UpdateClient(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的客户端ID",
		})
		return
	}

	var req struct {
		Name        string `json:"name"`
		RedirectURI string `json:"redirect_uri"`
		Description string `json:"description"`
		Status      int    `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误: " + err.Error(),
		})
		return
	}

	client, err := h.clientService.UpdateClient(id, req.Name, req.RedirectURI, req.Description, req.Status)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "客户端更新成功",
		"client":  client,
	})
}

// DeleteClient 删除客户端
func (h *ClientHandler) DeleteClient(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的客户端ID",
		})
		return
	}

	if err := h.clientService.DeleteClient(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "客户端删除成功",
	})
}
