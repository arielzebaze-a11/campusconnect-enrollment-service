package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/campusconnect/enrollment-service/internal/application/facade"
	"github.com/campusconnect/enrollment-service/internal/config"
	"github.com/campusconnect/enrollment-service/internal/domain/entity"
	"github.com/campusconnect/enrollment-service/internal/domain/strategy"
	"github.com/campusconnect/enrollment-service/internal/infrastructure/client"
	"github.com/campusconnect/enrollment-service/internal/infrastructure/http/handler"
	"github.com/campusconnect/enrollment-service/internal/infrastructure/messaging"
	"github.com/campusconnect/enrollment-service/internal/infrastructure/repository"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func registerEureka(eurekaURL, host, port string) {
	payload := fmt.Sprintf(`{
		"instance": {
			"instanceId": "%s:enrollment-service:%s",
			"hostName": "%s",
			"app": "ENROLLMENT-SERVICE",
			"ipAddr": "%s",
			"status": "UP",
			"port": {"$": %s, "@enabled": "true"},
			"healthCheckUrl": "http://%s:%s/health",
			"vipAddress": "ENROLLMENT-SERVICE",
			"dataCenterInfo": {"@class": "com.netflix.appinfo.InstanceInfo$DefaultDataCenterInfo", "name": "MyOwn"}
		}
	}`, host, port, host, host, port, host, port)

	go func() {
		httpClient := &http.Client{Timeout: 5 * time.Second}
		for {
			resp, err := httpClient.Post(eurekaURL+"/apps/ENROLLMENT-SERVICE", "application/json", bytes.NewBufferString(payload))
			if err == nil {
				resp.Body.Close()
			}
			time.Sleep(25 * time.Second)
		}
	}()
}

func main() {
	cfg := config.Load()

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("Impossible de se connecter à enrollment_db: %v", err)
	}
	if err := db.AutoMigrate(&entity.Enrollment{}, &entity.ProcessedEvent{}); err != nil {
		log.Fatalf("Échec migration GORM: %v", err)
	}

	repo := repository.NewGormEnrollmentRepository(db)
	clients := client.NewHTTPServiceClients(cfg.StudentServiceURL, cfg.CourseServiceURL)
	kafkaBus := messaging.NewKafkaBus(cfg.KafkaBrokers)

	strategies := []strategy.EligibilityStrategy{
		&strategy.ActiveStudentStrategy{},
		&strategy.CourseConfiguredStrategy{},
		&strategy.CapacityCheckStrategy{},
		&strategy.DuplicateEnrollmentStrategy{},
	}

	enrollFacade := facade.NewEnrollmentFacade(repo, clients, clients, kafkaBus, strategies)

	if cfg.KafkaEnabled {
		messaging.StartPaymentConsumer(context.Background(), cfg.KafkaBrokers, enrollFacade.ConfirmFromPaymentEvent)
	}

	if cfg.EurekaEnabled {
		registerEureka(cfg.EurekaURL, cfg.Hostname, cfg.Port)
	}

	r := gin.Default()
	_ = r.SetTrustedProxies(nil)

	h := handler.NewEnrollmentHandler(enrollFacade)
	h.RegisterRoutes(r, cfg.JWTSecret)

	log.Printf("ENROLLMENT-SERVICE opérationnel sur le port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}