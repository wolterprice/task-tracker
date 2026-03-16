package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"task-tracker/internal/api/rest/dto"
	"task-tracker/internal/api/rest/response" // ← добавляем!
	"task-tracker/internal/domain/service"
)

type TaskHandler struct {
	taskService *service.TaskService
}

func NewTaskHandler(taskService *service.TaskService) *TaskHandler {
	return &TaskHandler{taskService: taskService}
}

// Create — POST /api/tasks
func (h *TaskHandler) Create(c *gin.Context) {
	var req dto.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSONError(c, http.StatusBadRequest, "validation_error", map[string]string{
			"json": "invalid format or missing fields",
		})
		return
	}

	task, err := h.taskService.Create(c.Request.Context(), req.UserID, req.Title)
	if err != nil {
		response.FromServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, dto.TaskResponse{
		ID:        task.ID,
		UserID:    task.UserID,
		Title:     task.Title,
		Done:      task.Done,
		CreatedAt: task.CreatedAt,
	})
}

// List — GET /api/tasks?done=true&limit=20&offset=0
func (h *TaskHandler) List(c *gin.Context) {
	var donePtr *bool
	if doneStr := c.Query("done"); doneStr != "" {
		v, err := strconv.ParseBool(doneStr)
		if err != nil {
			response.JSONError(c, http.StatusBadRequest, "validation_error", map[string]string{
				"done": "must be true or false",
			})
			return
		}
		donePtr = &v
	}

	limit := 20
	if s := c.Query("limit"); s != "" {
		v, err := strconv.Atoi(s)
		if err != nil || v <= 0 {
			response.JSONError(c, http.StatusBadRequest, "validation_error", map[string]string{
				"limit": "must be positive integer",
			})
			return
		}
		limit = v
	}

	offset := 0
	if s := c.Query("offset"); s != "" {
		v, err := strconv.Atoi(s)
		if err != nil || v < 0 {
			response.JSONError(c, http.StatusBadRequest, "validation_error", map[string]string{
				"offset": "must be >= 0",
			})
			return
		}
		offset = v
	}

	tasks, err := h.taskService.List(c.Request.Context(), donePtr, limit, offset)
	if err != nil {
		response.FromServiceError(c, err)
		return
	}

	resp := make([]dto.TaskResponse, 0, len(tasks))
	for _, t := range tasks {
		resp = append(resp, dto.TaskResponse{
			ID:        t.ID,
			UserID:    t.UserID,
			Title:     t.Title,
			Done:      t.Done,
			CreatedAt: t.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, resp)
}

// GetByID — GET /api/tasks/:id
func (h *TaskHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		response.JSONError(c, http.StatusBadRequest, "validation_error", map[string]string{
			"id": "must be positive integer",
		})
		return
	}

	task, err := h.taskService.GetByID(c.Request.Context(), uint(id64))
	if err != nil {
		response.FromServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.TaskResponse{
		ID:        task.ID,
		UserID:    task.UserID,
		Title:     task.Title,
		Done:      task.Done,
		CreatedAt: task.CreatedAt,
	})
}

// Update — PATCH /api/tasks/:id
func (h *TaskHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		response.JSONError(c, http.StatusBadRequest, "validation_error", map[string]string{
			"id": "must be positive integer",
		})
		return
	}

	var req dto.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSONError(c, http.StatusBadRequest, "validation_error", map[string]string{
			"json": "invalid format",
		})
		return
	}

	task, err := h.taskService.Update(c.Request.Context(), uint(id64), req.Title, req.Done)
	if err != nil {
		response.FromServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.TaskResponse{
		ID:        task.ID,
		UserID:    task.UserID,
		Title:     task.Title,
		Done:      task.Done,
		CreatedAt: task.CreatedAt,
	})
}

// Delete — DELETE /api/tasks/:id
func (h *TaskHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		response.JSONError(c, http.StatusBadRequest, "validation_error", map[string]string{
			"id": "must be positive integer",
		})
		return
	}

	if err := h.taskService.Delete(c.Request.Context(), uint(id64)); err != nil {
		response.FromServiceError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}
