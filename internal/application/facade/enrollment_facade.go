package facade

import (
	"context"
	"net/http"
	"time"

	"github.com/campusconnect/enrollment-service/internal/application/dto"
	"github.com/campusconnect/enrollment-service/internal/domain/entity"
	"github.com/campusconnect/enrollment-service/internal/domain/state"
	"github.com/campusconnect/enrollment-service/internal/domain/strategy"
	"github.com/campusconnect/enrollment-service/internal/infrastructure/client"
	"github.com/campusconnect/enrollment-service/internal/infrastructure/messaging"
	"github.com/campusconnect/enrollment-service/internal/infrastructure/repository"
	"github.com/google/uuid"
)

type AppError struct {
	Code    int
	Message string
}

func (e *AppError) Error() string { return e.Message }

type EnrollmentFacade struct {
	repo       repository.EnrollmentRepository
	studentCli client.StudentClient
	courseCli  client.CourseClient
	publisher  messaging.EventPublisher
	strategies []strategy.EligibilityStrategy
}

func NewEnrollmentFacade(
	repo repository.EnrollmentRepository,
	studentCli client.StudentClient,
	courseCli client.CourseClient,
	publisher messaging.EventPublisher,
	strategies []strategy.EligibilityStrategy,
) *EnrollmentFacade {
	return &EnrollmentFacade{
		repo:       repo,
		studentCli: studentCli,
		courseCli:  courseCli,
		publisher:  publisher,
		strategies: strategies,
	}
}

func (f *EnrollmentFacade) EnrollStudent(ctx context.Context, userID uuid.UUID, req dto.EnrollCourseRequest, authHeader string) (*entity.Enrollment, error) {
	// 1. Résoudre le profil étudiant via user_id (Student Service)
	student, err := f.studentCli.GetStudentByUserID(ctx, userID, authHeader)
	if err != nil {
		return nil, &AppError{Code: http.StatusBadGateway, Message: "profil étudiant introuvable ou Student Service indisponible"}
	}

	// 2. Vérifier l'unicité locale (enrollment_db)
	already, err := f.repo.ExistsActive(student.StudentsID, req.CourseID, req.AcademicYear)
	if err != nil {
		return nil, &AppError{Code: http.StatusInternalServerError, Message: "erreur vérification d'unicité"}
	}

	// 3. Vérifier le paramétrage et les places disponibles (Course Service)
	avail, err := f.courseCli.GetAvailability(ctx, req.CourseID, authHeader)
	if err != nil {
		return nil, &AppError{Code: http.StatusBadGateway, Message: "cours introuvable ou Course Service indisponible"}
	}

	// 4. Exécuter toutes les stratégies d'éligibilité (Pattern Strategy)
	evalInput := strategy.EligibilityInput{
		StudentStatus:    student.Status,
		CourseConfigured: avail.IsConfigured,
		MaxCapacity:      avail.MaxCapacity,
		AvailableSeats:   avail.AvailableSeats,
		AlreadyEnrolled:  already,
	}
	for _, strat := range f.strategies {
		if err := strat.Validate(ctx, evalInput); err != nil {
			return nil, &AppError{Code: http.StatusConflict, Message: err.Error()}
		}
	}

	// 5. Réserver atomiquement la place dans Course Service
	if err := f.courseCli.ReserveSeat(ctx, req.CourseID, authHeader); err != nil {
		return nil, &AppError{Code: http.StatusConflict, Message: "impossible de réserver une place (cours complet ou indisponible)"}
	}

	// 6. Enregistrer dans enrollment_db (Compensation Saga si échec)
	now := time.Now().UTC()
	enrollment := &entity.Enrollment{
		EnrollmentID: uuid.New(),
		StudentsID:   student.StudentsID,
		CourseID:     req.CourseID,
		AcademicYear: req.AcademicYear,
		Status:       entity.StatusPendingPayment,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := f.repo.Create(enrollment); err != nil {
		_ = f.courseCli.ReleaseSeat(ctx, req.CourseID, authHeader)
		return nil, &AppError{Code: http.StatusInternalServerError, Message: "erreur enregistrement inscription"}
	}

	// 7. Publier enrollment.created sur Kafka
	_ = f.publisher.Publish(ctx, "enrollment.created", enrollment.StudentsID.String(), map[string]any{
		"eventId":      uuid.NewString(),
		"occurredAt":   now.Format(time.RFC3339),
		"enrollmentId": enrollment.EnrollmentID,
		"studentsId":   enrollment.StudentsID,
		"courseId":     enrollment.CourseID,
		"academicYear": enrollment.AcademicYear,
		"status":       enrollment.Status,
	})

	return enrollment, nil
}

func (f *EnrollmentFacade) ConfirmFromPaymentEvent(ctx context.Context, eventID, enrollmentID uuid.UUID) error {
	if f.repo.IsEventProcessed(eventID) {
		return nil
	}
	enrollment, err := f.repo.FindByID(enrollmentID)
	if err != nil {
		return err
	}
	if err := state.ForStatus(enrollment.Status).Confirm(enrollment); err != nil {
		return err
	}
	if err := f.repo.Update(enrollment); err != nil {
		return err
	}
	_ = f.publisher.Publish(ctx, "enrollment.confirmed", enrollment.StudentsID.String(), map[string]any{
		"eventId":      uuid.NewString(),
		"occurredAt":   time.Now().UTC().Format(time.RFC3339),
		"enrollmentId": enrollment.EnrollmentID,
		"studentsId":   enrollment.StudentsID,
		"courseId":     enrollment.CourseID,
	})
	return f.repo.MarkEventProcessed(eventID)
}

func (f *EnrollmentFacade) CancelEnrollment(ctx context.Context, enrollmentID uuid.UUID, authHeader string) (*entity.Enrollment, error) {
	enrollment, err := f.repo.FindByID(enrollmentID)
	if err != nil {
		return nil, &AppError{Code: http.StatusNotFound, Message: "inscription introuvable"}
	}
	if err := state.ForStatus(enrollment.Status).Cancel(enrollment); err != nil {
		return nil, &AppError{Code: http.StatusConflict, Message: err.Error()}
	}
	if err := f.repo.Update(enrollment); err != nil {
		return nil, &AppError{Code: http.StatusInternalServerError, Message: "erreur mise à jour statut"}
	}
	_ = f.courseCli.ReleaseSeat(ctx, enrollment.CourseID, authHeader)
	return enrollment, nil
}

func (f *EnrollmentFacade) GetStudentDashboard(studentsID uuid.UUID) (*dto.StudentDashboardDTO, error) {
	list, err := f.repo.FindByStudentsID(studentsID)
	if err != nil {
		return nil, err
	}
	confirmed, pending := 0, 0
	for _, item := range list {
		if item.Status == entity.StatusConfirmed {
			confirmed++
		} else if item.Status == entity.StatusPendingPayment {
			pending++
		}
	}
	return &dto.StudentDashboardDTO{
		StudentsID:       studentsID,
		TotalEnrollments: len(list),
		ConfirmedCount:   confirmed,
		PendingCount:     pending,
		Enrollments:      list,
	}, nil
}

func (f *EnrollmentFacade) GetCourseStudents(courseID uuid.UUID) ([]entity.Enrollment, error) {
	return f.repo.FindConfirmedByCourseID(courseID)
}

func (f *EnrollmentFacade) GetAdminStats() (*dto.AdminStatsDTO, error) {
	stats, err := f.repo.CountByStatus()
	if err != nil {
		return nil, err
	}
	return &dto.AdminStatsDTO{GeneratedAt: time.Now().UTC(), ByStatus: stats}, nil
}