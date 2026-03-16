package handlers

import (
	"net/http"
	"task-tracker/internal/domain/service"

	"github.com/gin-gonic/gin"
)

type VersionHandler struct {
	taskService *service.TaskService
}

func NewVersionHandler(taskService *service.TaskService) *VersionHandler {
	return &VersionHandler{taskService: taskService}
}

func (h *VersionHandler) GetVersion(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"version": h.taskService.Version(),
	})
}
