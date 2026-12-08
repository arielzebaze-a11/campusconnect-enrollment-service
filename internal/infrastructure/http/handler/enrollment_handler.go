package handler

import (
	"errors"
	"net/http"

	"github.com/campusconnect/enrollment-service/internal/application/dto"
	"github.com/campusconnect/enrollment-service/internal/application/facade"
	"github.com/campusconnect/enrollment-service/internal/infrastructure/http/middleware"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type EnrollmentHandler struct {
	facade *facade.EnrollmentFacade
}

func NewEnrollmentHandler(f *facade.EnrollmentFacade) *EnrollmentHandler {
	return &EnrollmentHandler{facade: f}
}

func (h *EnrollmentHandler) RegisterRoutes(r *gin.Engine, jwtSecret string) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "UP", "service": "ENROLLMENT-SERVICE"})
	})

	api := r.Group("/api/enrollments", middleware.AuthContext(jwtSecret))
	{
		api.POST("", h.Enroll)
		api.PUT("/:id/cancel", h.Cancel)
		api.GET("/student/:studentId", h.StudentDashboard)
		api.GET("/course/:courseId/students", h.CourseStudents)
		api.GET("/stats", h.AdminStats)
	}
}

func (h *EnrollmentHandler) Enroll(c *gin.Context) {
	rawUserID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user_id introuvable dans le contexte"})
		return
	}
	userID, err := uuid.Parse(rawUserID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id invalide"})
		return
	}

	var req dto.EnrollCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.facade.EnrollStudent(c.Request.Context(), userID, req, c.GetHeader("Authorization"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *EnrollmentHandler) Cancel(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "enrollment_id invalide"})
		return
	}
	res, err := h.facade.CancelEnrollment(c.Request.Context(), id, c.GetHeader("Authorization"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *EnrollmentHandler) StudentDashboard(c *gin.Context) {
	id, err := uuid.Parse(c.Param("studentId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "studentId invalide"})
		return
	}
	res, err := h.facade.GetStudentDashboard(id)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *EnrollmentHandler) CourseStudents(c *gin.Context) {
	id, err := uuid.Parse(c.Param("courseId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "courseId invalide"})
		return
	}
	res, err := h.facade.GetCourseStudents(id)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *EnrollmentHandler) AdminStats(c *gin.Context) {
	res, err := h.facade.GetAdminStats()
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func writeErr(c *gin.Context, err error) {
	var appErr *facade.AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
}