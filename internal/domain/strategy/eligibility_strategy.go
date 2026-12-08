package strategy

import (
	"context"
	"errors"
)

type EligibilityInput struct {
	StudentStatus    string
	CourseConfigured bool
	MaxCapacity      int
	AvailableSeats   int
	AlreadyEnrolled  bool
}

type EligibilityStrategy interface {
	Validate(ctx context.Context, input EligibilityInput) error
}

type ActiveStudentStrategy struct{}

func (s *ActiveStudentStrategy) Validate(_ context.Context, in EligibilityInput) error {
	if in.StudentStatus != "ACTIF" {
		return errors.New("dossier étudiant non actif : inscription impossible")
	}
	return nil
}

type CourseConfiguredStrategy struct{}

func (s *CourseConfiguredStrategy) Validate(_ context.Context, in EligibilityInput) error {
	if !in.CourseConfigured || in.MaxCapacity <= 0 {
		return errors.New("l'enseignant n'a pas encore finalisé le paramétrage de ce cours")
	}
	return nil
}

type CapacityCheckStrategy struct{}

func (s *CapacityCheckStrategy) Validate(_ context.Context, in EligibilityInput) error {
	if in.AvailableSeats <= 0 {
		return errors.New("cours complet : aucune place disponible")
	}
	return nil
}

type DuplicateEnrollmentStrategy struct{}

func (s *DuplicateEnrollmentStrategy) Validate(_ context.Context, in EligibilityInput) error {
	if in.AlreadyEnrolled {
		return errors.New("l'étudiant est déjà inscrit à ce cours pour cette année académique")
	}
	return nil
}