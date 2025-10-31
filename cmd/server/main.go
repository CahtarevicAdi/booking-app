package main

import (
	"booking-app/internal/adapters/email"
	"booking-app/internal/adapters/pdf"
	"booking-app/internal/adapters/repository"
	"booking-app/internal/application"
	"booking-app/internal/domain"
	"booking-app/internal/ports"
	"booking-app/internal/transport/httpapi"
	"booking-app/pkg/config"
	"booking-app/pkg/logger"
	"context"
	"go.uber.org/zap"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		panic("failed to load config: " + err.Error())
	}

	log, err := logger.New(cfg.AppEnv)
	if err != nil {
		panic("failed to init logger: " + err.Error())
	}
	defer func() { _ = log.Sync() }()

	log.Info("starting booking-app", zap.String("config", cfg.String()))
	log.Info("cors config", zap.Strings("allowed_origins", cfg.CORS.AllowedOrigins))

	db, err := repository.OpenSQLite(cfg.DBPath)
	if err != nil {
		log.Fatal("failed to open db", zap.Error(err))
	}

	{
		var count int64
		if err := db.Model(&domain.Conference{}).Count(&count).Error; err != nil {
			log.Fatal("failed to count conferences", zap.Error(err))
		}
		if count == 0 {
			c := domain.Conference{
				Name:             cfg.Conference.Name,
				TotalTickets:     cfg.Conference.TotalTickets,
				RemainingTickets: cfg.Conference.RemainingTickets,
			}
			if err := db.Create(&c).Error; err != nil {
				log.Fatal("failed to seed conference", zap.Error(err))
			}
			log.Info("seeded conference", zap.String("name", c.Name))
		}
	}

	userRepo, err := repository.NewSQLiteUserRepository(cfg.DBPath)
	if err != nil {
		log.Fatal("failed to init user repository", zap.Error(err))
	}
	confRepo := repository.NewSQLiteConferenceRepository(db)

	pdfGen := pdf.NewGoFPDFGenerator()

	var emailSender ports.EmailSender
	if cfg.Email.Mode == "real" {
		emailSender = email.NewGomailSender(
			cfg.Email.Host,
			cfg.Email.Port,
			cfg.Email.Username,
			cfg.Email.Password,
			cfg.Email.From,
		)
		log.Info("email sender enabled (real SMTP)")
	} else {
		emailSender = email.NewMockGomailSender()
		log.Info("email sender enabled (mock)")
	}

	service := application.NewBookingService(userRepo, confRepo, emailSender, pdfGen)

	handler := httpapi.NewBookingHandler(service)
	router := httpapi.NewRouter(handler, cfg.CORS.AllowedOrigins)

	srv := &http.Server{
		Addr:         cfg.ServerPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("server failed to start", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Info("shutting down server...")
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("server forced to shutdown", zap.Error(err))
	}
	log.Info("server exited gracefully")
}
