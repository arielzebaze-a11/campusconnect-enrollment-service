package strategy_test

import (
	"testing"

	"github.com/campusconnect/enrollment-service/internal/domain/entity"
	"github.com/campusconnect/enrollment-service/internal/domain/strategy"
	"github.com/stretchr/testify/assert"
)

func TestCapacityCheckStrategy_RejectsWhenCourseIsFull(t *testing.T) {
	s := &strategy.CapacityCheckStrategy{}
	ctx := &model.EligibilityContext{
		Course: &model.CourseInfo{
			CourseID:       "550e8400-e29b-41d4-a716-446655440000",
			MaxCapacity:    30,
			EnrolledCount:  30,
			AvailableSeats: 0,
			IsConfigured:   true,
		},
	}

	err := s.Validate(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "complet")
}

func TestActiveStudentStrategy_RejectsSuspendedStudent(t *testing.T) {
	s := &strategy.ActiveStudentStrategy{}
	ctx := &model.EligibilityContext{
		Student: &model.StudentInfo{
			StudentsID: "24b01bd4-ef52-4606-8767-7909a91199b6",
			Status:     "SUSPENDU",
		},
	}

	err := s.Validate(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "ACTIF")
}