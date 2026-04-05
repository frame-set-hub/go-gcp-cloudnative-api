package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/framest/go-gcp-cloudnative-api/backend/internal/delivery/http/middleware"
	"github.com/framest/go-gcp-cloudnative-api/backend/internal/usecase"
	"github.com/framest/go-gcp-cloudnative-api/backend/pkg/response"
)

type TaskHandler struct {
	uc *usecase.TaskUseCase
}

func NewTaskHandler(uc *usecase.TaskUseCase) *TaskHandler {
	return &TaskHandler{uc: uc}
}

func (h *TaskHandler) List(c *gin.Context) {
	uid := c.MustGet(middleware.CtxUserIDKey).(uuid.UUID)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	sort := c.DefaultQuery("sort", "created_at")
	order := c.DefaultQuery("order", "desc")
	cursorStr := c.Query("cursor")

	var status *usecase.TaskStatus
	if s := c.Query("status"); s != "" {
		st, ok := usecase.ParseTaskStatusQuery(s)
		if !ok {
			response.JSONError(c, 400, "VALIDATION_ERROR", "invalid status")
			return
		}
		status = &st
	}
	var priority *usecase.TaskPriority
	if p := c.Query("priority"); p != "" {
		pr, ok := usecase.ParseTaskPriorityQuery(p)
		if !ok {
			response.JSONError(c, 400, "VALIDATION_ERROR", "invalid priority")
			return
		}
		priority = &pr
	}

	var cursor *usecase.TaskCursor
	if cursorStr != "" {
		cur, ok := usecase.ParseTaskCursor(cursorStr)
		if !ok {
			response.JSONError(c, 400, "VALIDATION_ERROR", "invalid cursor")
			return
		}
		cursor = cur
	}

	out, err := h.uc.ListTasks(c.Request.Context(), uid, usecase.TaskListParams{
		Page: page, Limit: limit, Status: status, Priority: priority,
		Sort: sort, Order: order, Cursor: cursor,
	})
	if err != nil {
		response.JSONError(c, 500, "INTERNAL_ERROR", "failed to list tasks")
		return
	}
	c.JSON(http.StatusOK, out)
}

type createTaskBody struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Priority    string     `json:"priority"`
	DueDate     *time.Time `json:"dueDate"`
}

func (h *TaskHandler) Create(c *gin.Context) {
	uid := c.MustGet(middleware.CtxUserIDKey).(uuid.UUID)
	var body createTaskBody
	if err := c.ShouldBindJSON(&body); err != nil {
		response.JSONError(c, 400, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	out, err := h.uc.CreateTask(c.Request.Context(), uid, usecase.CreateTaskInput{
		Title: body.Title, Description: body.Description, Priority: body.Priority, DueDate: body.DueDate,
	})
	if err != nil {
		writeTaskErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

func (h *TaskHandler) Get(c *gin.Context) {
	uid := c.MustGet(middleware.CtxUserIDKey).(uuid.UUID)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.JSONError(c, 400, "VALIDATION_ERROR", "invalid task id")
		return
	}
	out, err := h.uc.GetTask(c.Request.Context(), uid, id)
	if err != nil {
		writeTaskErr(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

type patchStatusBody struct {
	Status string `json:"status"`
}

func (h *TaskHandler) PatchStatus(c *gin.Context) {
	uid := c.MustGet(middleware.CtxUserIDKey).(uuid.UUID)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.JSONError(c, 400, "VALIDATION_ERROR", "invalid task id")
		return
	}
	var body patchStatusBody
	if err := c.ShouldBindJSON(&body); err != nil {
		response.JSONError(c, 400, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	out, err := h.uc.UpdateTaskStatus(c.Request.Context(), uid, id, usecase.UpdateTaskStatusInput{Status: body.Status})
	if err != nil {
		writeTaskErr(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

func (h *TaskHandler) Delete(c *gin.Context) {
	uid := c.MustGet(middleware.CtxUserIDKey).(uuid.UUID)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.JSONError(c, 400, "VALIDATION_ERROR", "invalid task id")
		return
	}
	if err := h.uc.DeleteTask(c.Request.Context(), uid, id); err != nil {
		writeTaskErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type eventsBody struct {
	Message string `json:"message"`
}

func (h *TaskHandler) PublishDemo(c *gin.Context) {
	uid := c.MustGet(middleware.CtxUserIDKey).(uuid.UUID)
	var body eventsBody
	if err := c.ShouldBindJSON(&body); err != nil {
		response.JSONError(c, 400, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	out, err := h.uc.PublishDemo(c.Request.Context(), uid, usecase.PublishDemoInput{Message: body.Message})
	if err != nil {
		response.JSONError(c, 500, "INTERNAL_ERROR", "Pub/Sub publish failed")
		return
	}
	c.JSON(http.StatusOK, out)
}

func writeTaskErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, usecase.ErrInvalidInput):
		response.JSONError(c, 400, "VALIDATION_ERROR", err.Error())
	case errors.Is(err, usecase.ErrNotFound):
		response.JSONError(c, 404, "NOT_FOUND", "task not found")
	case errors.Is(err, usecase.ErrForbidden):
		response.JSONError(c, 403, "FORBIDDEN", "forbidden")
	default:
		response.JSONError(c, 500, "INTERNAL_ERROR", "internal server error")
	}
}
