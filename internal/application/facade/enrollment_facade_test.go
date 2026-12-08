package facade_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/campusconnect/enrollment-service/internal/application/dto"
	"github.com/campusconnect/enrollment-service/internal/application/facade"
	"github.com/campusconnect/enrollment-service/internal/domain/entity"
	"github.com/campusconnect/enrollment-service/internal/domain/strategy"
	"github.com/campusconnect/enrollment-service/internal/infrastructure/client"
	"github.com/google/uuid"
)

type stubRepo struct {
	exists    bool
	processed bool
	saved     *entity.Enrollment
}

func (s *stubRepo) Create(e *entity.Enrollment) error                       { s.saved = e; return nil }
func (s *stubRepo) Update(e *entity.Enrollment) error                       { s.saved = e; return nil }
func (s *stubRepo) FindByID(id uuid.UUID) (*entity.Enrollment, error)       { return &entity.Enrollment{EnrollmentID: id, Status: entity.StatusPendingPayment}, nil }
func (s *stubRepo) ExistsActive(_, _ uuid.UUID, _ string) (bool, error)     { return s.exists, nil }
func (s *stubRepo) FindByStudentsID(_ uuid.UUID) ([]entity.Enrollment, error) { return []entity.Enrollment{{Status: entity.StatusConfirmed}}, nil }
func (s *stubRepo) FindConfirmedByCourseID(_ uuid.UUID) ([]entity.Enrollment, error) { return nil, nil }
func (s *stubRepo) CountByStatus() (map[string]int64, error)                { return map[string]int64{"CONFIRMED": 1}, nil }
func (s *stubRepo) IsEventProcessed(_ uuid.UUID) bool                       { return s.processed }
func (s *stubRepo) MarkEventProcessed(_ uuid.UUID) error                    { s.processed = true; return nil }

type stubClients struct {
	studentStatus string
	configured    bool
	seats         int
	released      bool
}

func (s *stubClients) GetStudentByUserID(_ context.Context, uid uuid.UUID, _ string) (*client.StudentProfile, error) {
	return &client.StudentProfile{StudentsID: uuid.New(), UserID: uid, Status: s.studentStatus}, nil
}
func (s *stubClients) GetAvailability(_ context.Context, cid uuid.UUID, _ string) (*client.CourseAvailability, error) {
	return &client.CourseAvailability{CourseID: cid, IsConfigured: s.configured, MaxCapacity: 30, AvailableSeats: s.seats}, nil
}
func (s *stubClients) ReserveSeat(_ context.Context, _ uuid.UUID, _ string) error { return nil }
func (s *stubClients) ReleaseSeat(_ context.Context, _ uuid.UUID, _ string) error { s.released = true; return nil }

type stubPublisher struct{}

func (s *stubPublisher) Publish(_ context.Context, _, _ string, _ any) error { return nil }

func newTestFacade(repo *stubRepo, cli *stubClients) *facade.EnrollmentFacade {
	return facade.NewEnrollmentFacade(repo, cli, cli, &stubPublisher{}, []strategy.EligibilityStrategy{
		&strategy.ActiveStudentStrategy{},
		&strategy.CourseConfiguredStrategy{},
		&strategy.CapacityCheckStrategy{},
		&strategy.DuplicateEnrollmentStrategy{},
	})
}

func TestEnrollStudent_Success(t *testing.T) {
	repo := &stubRepo{}
	f := newTestFacade(repo, &stubClients{studentStatus: "ACTIF", configured: true, seats: 5})

	res, err := f.EnrollStudent(context.Background(), uuid.New(), dto.EnrollCourseRequest{
		CourseID: uuid.New(), AcademicYear: "2026-2027",
	}, "Bearer token")

	if err != nil || res.Status != entity.StatusPendingPayment {
		t.Fatalf("attendu PENDING_PAYMENT, obtenu err=%v", err)
	}
}

func TestEnrollStudent_CourseNotConfigured(t *testing.T) {
	f := newTestFacade(&stubRepo{}, &stubClients{studentStatus: "ACTIF", configured: false, seats: 0})

	_, err := f.EnrollStudent(context.Background(), uuid.New(), dto.EnrollCourseRequest{
		CourseID: uuid.New(), AcademicYear: "2026-2027",
	}, "Bearer token")

	appErr, ok := err.(*facade.AppError)
	if !ok || appErr.Code != http.StatusConflict {
		t.Fatalf("attendu 409 Conflict si cours non paramétré, obtenu %v", err)
	}
}

func TestEnrollStudent_CourseFull(t *testing.T) {
	f := newTestFacade(&stubRepo{}, &stubClients{studentStatus: "ACTIF", configured: true, seats: 0})

	_, err := f.EnrollStudent(context.Background(), uuid.New(), dto.EnrollCourseRequest{
		CourseID: uuid.New(), AcademicYear: "2026-2027",
	}, "Bearer token")

	appErr, ok := err.(*facade.AppError)
	if !ok || appErr.Code != http.StatusConflict {
		t.Fatalf("attendu 409 Conflict si cours complet, obtenu %v", err)
	}
}

func TestConfirmFromPaymentEvent_Idempotent(t *testing.T) {
	repo := &stubRepo{}
	f := newTestFacade(repo, &stubClients{studentStatus: "ACTIF", configured: true, seats: 5})

	eventID := uuid.New()
	enrollmentID := uuid.New()

	if err := f.ConfirmFromPaymentEvent(context.Background(), eventID, enrollmentID); err != nil {
		t.Fatalf("erreur confirmation: %v", err)
	}
	if repo.saved.Status != entity.StatusConfirmed {
		t.Fatalf("attendu CONFIRMED, obtenu %s", repo.saved.Status)
	}
	// Second appel avec le même eventID : doit être ignoré sans erreur
	if err := f.ConfirmFromPaymentEvent(context.Background(), eventID, enrollmentID); err != nil {
		t.Fatalf("idempotence échouée: %v", err)
	}
}