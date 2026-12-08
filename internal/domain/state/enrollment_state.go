package state

import (
	"errors"
	"github.com/campusconnect/enrollment-service/internal/domain/entity"
)

type EnrollmentState interface {
	Confirm(e *entity.Enrollment) error
	Cancel(e *entity.Enrollment) error
}

func ForStatus(status entity.EnrollmentStatus) EnrollmentState {
	switch status {
	case entity.StatusPendingPayment:
		return &PendingPaymentState{}
	case entity.StatusConfirmed:
		return &ConfirmedState{}
	default:
		return &CancelledState{}
	}
}

type PendingPaymentState struct{}

func (s *PendingPaymentState) Confirm(e *entity.Enrollment) error {
	e.Status = entity.StatusConfirmed
	return nil
}

func (s *PendingPaymentState) Cancel(e *entity.Enrollment) error {
	e.Status = entity.StatusCancelled
	return nil
}

type ConfirmedState struct{}

func (s *ConfirmedState) Confirm(_ *entity.Enrollment) error {
	return errors.New("cette inscription est déjà confirmée")
}

func (s *ConfirmedState) Cancel(e *entity.Enrollment) error {
	e.Status = entity.StatusCancelled
	return nil
}

type CancelledState struct{}

func (s *CancelledState) Confirm(_ *entity.Enrollment) error {
	return errors.New("impossible de confirmer une inscription annulée")
}

func (s *CancelledState) Cancel(_ *entity.Enrollment) error {
	return errors.New("cette inscription est déjà annulée")
}