package dto

import (
	"time"
	"github.com/campusconnect/enrollment-service/internal/domain/entity"
	"github.com/google/uuid"
)

type EnrollCourseRequest struct {
	CourseID     uuid.UUID `json:"course_id" binding:"required"`
	AcademicYear string    `json:"academic_year" binding:"required"`
}

type StudentDashboardDTO struct {
	StudentsID       uuid.UUID           `json:"students_id"`
	TotalEnrollments int                 `json:"total_enrollments"`
	ConfirmedCount   int                 `json:"confirmed_count"`
	PendingCount     int                 `json:"pending_count"`
	Enrollments      []entity.Enrollment `json:"enrollments"`
}

type AdminStatsDTO struct {
	GeneratedAt time.Time        `json:"generated_at"`
	ByStatus    map[string]int64 `json:"by_status"`
}