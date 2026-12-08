package config

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

type Config struct {
	Port              string
	Hostname          string
	DatabaseURL       string
	EurekaURL         string
	EurekaEnabled     bool
	KafkaEnabled      bool
	ConfigServerURL   string
	Profile           string
	StudentServiceURL string
	CourseServiceURL  string
	KafkaBrokers      []string
	JWTSecret         string
}

func Load() *Config {
	cfg := &Config{
		Port:              getEnv("PORT", "8004"),
		Hostname:          getEnv("HOSTNAME", "enrollment-service"),
		DatabaseURL:       getEnv("DATABASE_URL", "host=localhost user=campus_enrollment password=enrollment_password_dev dbname=enrollment_db port=5436 sslmode=disable"),
		EurekaURL:         getEnv("EUREKA_URL", "http://localhost:8761/eureka"),
		EurekaEnabled:     getEnv("EUREKA_ENABLED", "true") == "true",
		KafkaEnabled:      getEnv("KAFKA_ENABLED", "true") == "true",
		ConfigServerURL:   getEnv("CONFIG_SERVER_URL", "http://localhost:8888"),
		Profile:           getEnv("APP_PROFILE", "dev"),
		StudentServiceURL: getEnv("STUDENT_SERVICE_URL", "http://localhost:8002"),
		CourseServiceURL:  getEnv("COURSE_SERVICE_URL", "http://localhost:8003"),
		KafkaBrokers:      strings.Split(getEnv("KAFKA_BROKERS", "localhost:9092"), ","),
		JWTSecret:         getEnv("JWT_SECRET", "CampusConnectSecretKeyForJwtSigningMustBeAtLeast256BitsLong2026"),
	}
	cfg.loadFromSpringConfigServer()
	return cfg
}

func (c *Config) loadFromSpringConfigServer() {
	client := &http.Client{Timeout: 3 * time.Second}
	url := fmt.Sprintf("%s/enrollment-service/%s", c.ConfigServerURL, c.Profile)
	resp, err := client.Get(url)
	if err != nil || resp.StatusCode != http.StatusOK {
		return
	}
	defer resp.Body.Close()

	var payload struct {
		PropertySources []struct {
			Source map[string]any `json:"source"`
		} `json:"propertySources"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return
	}
	for i := len(payload.PropertySources) - 1; i >= 0; i-- {
		src := payload.PropertySources[i].Source
		if v, ok := src["jwt.secret"].(string); ok && v != "" {
			c.JWTSecret = v
		}
		if v, ok := src["clients.student-service-url"].(string); ok && v != "" {
			c.StudentServiceURL = v
		}
		if v, ok := src["clients.course-service-url"].(string); ok && v != "" {
			c.CourseServiceURL = v
		}
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}