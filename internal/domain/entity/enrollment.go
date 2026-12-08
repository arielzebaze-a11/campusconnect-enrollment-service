package entity

import (
	"time"
	"github.com/google/uuid"
)

type EnrollmentStatus string

const (
	StatusPendingPayment EnrollmentStatus = "PENDING_PAYMENT"
	StatusConfirmed      EnrollmentStatus = "CONFIRMED"
	StatusCancelled      EnrollmentStatus = "CANCELLED"
)

type Enrollment struct {
	EnrollmentID uuid.UUID        `gorm:"column:enrollment_id;type:uuid;primaryKey" json:"enrollment_id"`
	StudentsID   uuid.UUID        `gorm:"column:students_id;type:uuid;not null;index" json:"students_id"`
	CourseID     uuid.UUID        `gorm:"column:course_id;type:uuid;not null;index" json:"course_id"`
	AcademicYear string           `gorm:"column:academic_year;type:varchar(20);not null" json:"academic_year"`
	Status       EnrollmentStatus `gorm:"column:status;type:varchar(30);not null;default:'PENDING_PAYMENT'" json:"status"`
	CreatedAt    time.Time        `gorm:"column:created_at" json:"created_at"`
	UpdatedAt    time.Time        `gorm:"column:updated_at" json:"updated_at"`
}

type ProcessedEvent struct {
	EventID     uuid.UUID `gorm:"column:event_id;type:uuid;primaryKey"`
	ProcessedAt time.Time `gorm:"column:processed_at"`
}