package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/sony/gobreaker"
)

type StudentProfile struct {
	StudentsID uuid.UUID `json:"students_id"`
	UserID     uuid.UUID `json:"user_id"`
	Matricule  string    `json:"matricule"`
	Status     string    `json:"status"`
}

type CourseAvailability struct {
	CourseID       uuid.UUID `json:"course_id"`
	Title          string    `json:"title"`
	MaxCapacity    int       `json:"max_capacity"`
	EnrolledCount  int       `json:"enrolled_count"`
	AvailableSeats int       `json:"available_seats"`
	IsConfigured   bool      `json:"is_configured"`
}

type StudentClient interface {
	GetStudentByUserID(ctx context.Context, userID uuid.UUID, authHeader string) (*StudentProfile, error)
}

type CourseClient interface {
	GetAvailability(ctx context.Context, courseID uuid.UUID, authHeader string) (*CourseAvailability, error)
	ReserveSeat(ctx context.Context, courseID uuid.UUID, authHeader string) error
	ReleaseSeat(ctx context.Context, courseID uuid.UUID, authHeader string) error
}

type HTTPServiceClients struct {
	studentURL string
	courseURL  string
	httpClient *http.Client
	cb         *gobreaker.CircuitBreaker
}

func NewHTTPServiceClients(studentURL, courseURL string) *HTTPServiceClients {
	return &HTTPServiceClients{
		studentURL: studentURL,
		courseURL:  courseURL,
		httpClient: &http.Client{Timeout: 5 * time.Second},
		cb: gobreaker.NewCircuitBreaker(gobreaker.Settings{
			Name:        "CampusExternalClientsCB",
			MaxRequests: 3,
			Timeout:     15 * time.Second,
		}),
	}
}

func (c *HTTPServiceClients) GetStudentByUserID(ctx context.Context, userID uuid.UUID, authHeader string) (*StudentProfile, error) {
	out, err := c.cb.Execute(func() (interface{}, error) {
		url := fmt.Sprintf("%s/api/students/user/%s", c.studentURL, userID)
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if authHeader != "" {
			req.Header.Set("Authorization", authHeader)
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("student-service HTTP %d", resp.StatusCode)
		}
		var profile StudentProfile
		if err := json.NewDecoder(resp.Body).Decode(&profile); err != nil {
			return nil, err
		}
		return &profile, nil
	})
	if err != nil {
		return nil, err
	}
	return out.(*StudentProfile), nil
}

func (c *HTTPServiceClients) GetAvailability(ctx context.Context, courseID uuid.UUID, authHeader string) (*CourseAvailability, error) {
	out, err := c.cb.Execute(func() (interface{}, error) {
		url := fmt.Sprintf("%s/api/courses/%s/availability", c.courseURL, courseID)
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if authHeader != "" {
			req.Header.Set("Authorization", authHeader)
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("course-service HTTP %d", resp.StatusCode)
		}
		var avail CourseAvailability
		if err := json.NewDecoder(resp.Body).Decode(&avail); err != nil {
			return nil, err
		}
		return &avail, nil
	})
	if err != nil {
		return nil, err
	}
	return out.(*CourseAvailability), nil
}

func (c *HTTPServiceClients) ReserveSeat(ctx context.Context, courseID uuid.UUID, authHeader string) error {
	_, err := c.cb.Execute(func() (interface{}, error) {
		url := fmt.Sprintf("%s/api/courses/%s/reserve-seat", c.courseURL, courseID)
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
		if authHeader != "" {
			req.Header.Set("Authorization", authHeader)
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("échec réservation siège: HTTP %d", resp.StatusCode)
		}
		return nil, nil
	})
	return err
}

func (c *HTTPServiceClients) ReleaseSeat(ctx context.Context, courseID uuid.UUID, authHeader string) error {
	_, err := c.cb.Execute(func() (interface{}, error) {
		url := fmt.Sprintf("%s/api/courses/%s/release-seat", c.courseURL, courseID)
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
		if authHeader != "" {
			req.Header.Set("Authorization", authHeader)
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("échec libération siège: HTTP %d", resp.StatusCode)
		}
		return nil, nil
	})
	return err
}