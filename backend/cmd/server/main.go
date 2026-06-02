package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/crucible/crucible/internal/ai/proxy"
	"github.com/crucible/crucible/internal/app/auth"
	appdash "github.com/crucible/crucible/internal/app/dashboard"
	applab "github.com/crucible/crucible/internal/app/lab"
	appmaps "github.com/crucible/crucible/internal/app/maps"
	appreview "github.com/crucible/crucible/internal/app/review"
	apptracks "github.com/crucible/crucible/internal/app/tracks"
	"github.com/crucible/crucible/internal/config"
	"github.com/crucible/crucible/internal/controller/reviewflagger"
	"github.com/crucible/crucible/internal/controller/sessioncleanup"
	"github.com/crucible/crucible/internal/grader"
	"github.com/crucible/crucible/internal/httpapi"
	authhandler "github.com/crucible/crucible/internal/httpapi/auth"
	dashhandler "github.com/crucible/crucible/internal/httpapi/dashboard"
	labhandler "github.com/crucible/crucible/internal/httpapi/lab"
	mapshandler "github.com/crucible/crucible/internal/httpapi/maps"
	reviewhandler "github.com/crucible/crucible/internal/httpapi/review"
	settingshandler "github.com/crucible/crucible/internal/httpapi/settings"
	trackshandler "github.com/crucible/crucible/internal/httpapi/tracks"
	"github.com/crucible/crucible/internal/postgres"
	"github.com/crucible/crucible/internal/security/password"
	"github.com/crucible/crucible/internal/security/sessioncookie"
	"github.com/crucible/crucible/internal/security/secretbox"
	"github.com/crucible/crucible/internal/seed"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	// Database
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := postgres.Open(ctx, postgres.Config{URL: cfg.DatabaseURL})
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	// Migrations
	if err := postgres.RunMigrations(ctx, db.Pool, "migrations"); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	// Seed development data
	if cfg.AppEnv == "development" {
		if err := seed.SeedDevOpsMap(ctx, db.Pool); err != nil {
			log.Printf("seed warning (maps): %v", err)
		}
		if err := seed.SeedLinuxMasteryTrack(ctx, db.Pool); err != nil {
			log.Printf("seed warning (track): %v", err)
		}
		if err := seed.SeedLabEnvironments(ctx, db.Pool); err != nil {
			log.Printf("seed warning (labs): %v", err)
		}
	}

	// Repositories
	userRepo := postgres.NewUserRepo(db)
	sessionRepo := postgres.NewSessionRepo(db)
	mapRepo := postgres.NewMapRepo(db)
	knowledgeRepo := postgres.NewKnowledgeRepo(db)

	// Security
	hasher := password.Hasher{}
	tokenGen := sessioncookie.TokenGenerator{}
	encryptionKey := []byte(cfg.EncryptionKey[:32])
	secretBox, err := secretbox.New(encryptionKey)
	if err != nil {
		log.Fatalf("secretbox: %v", err)
	}

	// Auth service
	sessionTTL := 7 * 24 * time.Hour
	authSvc := auth.NewService(userRepo, sessionRepo, hasher, &tokenGen, sessionTTL)

	// Session cleanup
	cleanupCtrl := sessioncleanup.New(authSvc, 1*time.Hour)
	cleanupCtrl.Start(context.Background())
	defer cleanupCtrl.Stop()

	// Maps service
	mapSvc := appmaps.NewService(mapRepo, knowledgeRepo)

	// Curriculum service
	curriculumRepo := postgres.NewCurriculumRepo(db)
	trackSvc := apptracks.NewService(curriculumRepo, mapRepo)

	// Settings repo
	settingsRepo := postgres.NewSettingsRepo(db)

	// Auth HTTP handler
	authHandler := authhandler.New(authSvc, cfg.CookieSecure)

	// Maps HTTP handler
	mapsH := mapshandler.New(mapSvc)

	// Tracks HTTP handler
	tracksH := trackshandler.NewHandler(trackSvc)

	// Review service + handler + background flagger
	reviewSvc := appreview.NewService(knowledgeRepo)
	reviewH := reviewhandler.NewHandler(reviewSvc)

	reviewFlagCtrl := reviewflagger.New(knowledgeRepo)
	go reviewFlagCtrl.Run(context.Background())

	// Dashboard service + handler
	dashSvc := appdash.NewService(curriculumRepo, knowledgeRepo, mapRepo, settingsRepo, knowledgeRepo)
	dashH := dashhandler.NewHandler(dashSvc)

	// Settings HTTP handler
	settingsH := settingshandler.NewHandler(settingsRepo, secretBox)

	// AI proxy (uses settings repo for key retrieval + decryption)
	aiProxy := proxy.NewClient(settingsRepo, secretBox)

	// Grader — uses real AI if provider is configured, mock if not
	aiGrader := grader.NewAIGrader(aiProxy)

	// Lab service + handler (with knowledge tracking for skill states)
	labRepo := postgres.NewLabRepo(db)
	labSvc := applab.NewService(labRepo, aiGrader, knowledgeRepo)
	labH := labhandler.NewHandler(labSvc)

	// Router and server
	router := httpapi.NewRouter(authHandler, authSvc, mapsH, tracksH, dashH, settingsH, labH, reviewH, cfg.FrontendOrigin)
	server := httpapi.NewServer(":"+cfg.AppPort, router)

	go func() {
		log.Printf("server starting on :%s (%s)", cfg.AppPort, cfg.AppEnv)
		if err := server.Start(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("server shutting down...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server forced shutdown: %v", err)
	}
	log.Println("server stopped")
}
