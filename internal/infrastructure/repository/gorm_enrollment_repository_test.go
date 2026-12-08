package repository_test

import (
	"os"
	"testing"
	"time"

	"github.com/campusconnect/enrollment-service/internal/domain/entity"
	"github.com/campusconnect/enrollment-service/internal/infrastructure/repository"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestGormEnrollmentRepository_Integration(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=campus_enrollment password=enrollment_password_dev dbname=enrollment_db port=5436 sslmode=disable"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	require.NoError(t, err, "Connexion à PostgreSQL (5436) requise")
	require.NoError(t, db.AutoMigrate(&entity.Enrollment{}, &entity.ProcessedEvent{}))

	repo := repository.NewGormEnrollmentRepository(db)

	// 1. Insertion réelle dans PostgreSQL
	now := time.Now().UTC()
	enr := &entity.Enrollment{
		EnrollmentID: uuid.New(),
		StudentsID:   uuid.MustParse("24b01bd4-ef52-4606-8767-7909a91199b6"),
		CourseID:     uuid.New(),
		AcademicYear: "2026-2027",
		Status:       entity.StatusPendingPayment,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	require.NoError(t, repo.Create(enr))

	// 2. Relecture par UUID depuis PostgreSQL
	found, err := repo.FindByID(enr.EnrollmentID)
	require.NoError(t, err)
	assert.Equal(t, enr.StudentsID, found.StudentsID)
	assert.Equal(t, entity.StatusPendingPayment, found.Status)

	// 3. Vérification de l'idempotence Kafka en base
	eventID := uuid.New()
	assert.False(t, repo.IsEventProcessed(eventID))
	require.NoError(t, repo.MarkEventProcessed(eventID))
	assert.True(t, repo.IsEventProcessed(eventID))

	// 4. Nettoyage de l'enregistrement de test
	db.Delete(&entity.Enrollment{}, "enrollment_id = ?", enr.EnrollmentID)
}
