package repository

import (
	"time"

	"github.com/campusconnect/enrollment-service/internal/domain/entity"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type EnrollmentRepository interface {
	Create(e *entity.Enrollment) error
	Update(e *entity.Enrollment) error
	FindByID(id uuid.UUID) (*entity.Enrollment, error)
	ExistsActive(studentsID, courseID uuid.UUID, academicYear string) (bool, error)
	FindByStudentsID(studentsID uuid.UUID) ([]entity.Enrollment, error)
	FindConfirmedByCourseID(courseID uuid.UUID) ([]entity.Enrollment, error)
	CountByStatus() (map[string]int64, error)
	IsEventProcessed(eventID uuid.UUID) bool
	MarkEventProcessed(eventID uuid.UUID) error
}

type GormEnrollmentRepository struct {
	db *gorm.DB
}

func NewGormEnrollmentRepository(db *gorm.DB) *GormEnrollmentRepository {
	return &GormEnrollmentRepository{db: db}
}

func (r *GormEnrollmentRepository) Create(e *entity.Enrollment) error {
	return r.db.Create(e).Error
}

func (r *GormEnrollmentRepository) Update(e *entity.Enrollment) error {
	e.UpdatedAt = time.Now().UTC()
	return r.db.Save(e).Error
}

func (r *GormEnrollmentRepository) FindByID(id uuid.UUID) (*entity.Enrollment, error) {
	var e entity.Enrollment
	if err := r.db.First(&e, "enrollment_id = ?", id).Error; err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *GormEnrollmentRepository) ExistsActive(studentsID, courseID uuid.UUID, academicYear string) (bool, error) {
	var count int64
	err := r.db.Model(&entity.Enrollment{}).
		Where("students_id = ? AND course_id = ? AND academic_year = ? AND status != ?",
			studentsID, courseID, academicYear, entity.StatusCancelled).
		Count(&count).Error
	return count > 0, err
}

func (r *GormEnrollmentRepository) FindByStudentsID(studentsID uuid.UUID) ([]entity.Enrollment, error) {
	var list []entity.Enrollment
	err := r.db.Where("students_id = ?", studentsID).Order("created_at desc").Find(&list).Error
	return list, err
}

func (r *GormEnrollmentRepository) FindConfirmedByCourseID(courseID uuid.UUID) ([]entity.Enrollment, error) {
	var list []entity.Enrollment
	err := r.db.Where("course_id = ? AND status = ?", courseID, entity.StatusConfirmed).Find(&list).Error
	return list, err
}

func (r *GormEnrollmentRepository) CountByStatus() (map[string]int64, error) {
	type statRow struct {
		Status string
		Total  int64
	}
	var rows []statRow
	err := r.db.Model(&entity.Enrollment{}).Select("status, count(*) as total").Group("status").Scan(&rows).Error
	res := make(map[string]int64)
	for _, row := range rows {
		res[row.Status] = row.Total
	}
	return res, err
}

func (r *GormEnrollmentRepository) IsEventProcessed(eventID uuid.UUID) bool {
	var count int64
	r.db.Model(&entity.ProcessedEvent{}).Where("event_id = ?", eventID).Count(&count)
	return count > 0
}

func (r *GormEnrollmentRepository) MarkEventProcessed(eventID uuid.UUID) error {
	return r.db.Create(&entity.ProcessedEvent{
		EventID:     eventID,
		ProcessedAt: time.Now().UTC(),
	}).Error
}