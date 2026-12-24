package main

import (
	"context"
	"fmt"
	"github.com/gojangframework/gojang/app/access"
	"github.com/gojangframework/gojang/app/gojang/authz"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gojangframework/gojang/app/gojang/utils"
	"github.com/gojangframework/gojang/app/pages"
	"github.com/gojangframework/gojang/app/posts"

	"github.com/gojangframework/gojang/app/gojang/admin"
	"github.com/gojangframework/gojang/app/gojang/config"
	"github.com/gojangframework/gojang/app/gojang/http/handlers"
	"github.com/gojangframework/gojang/app/gojang/http/middleware"
	"github.com/gojangframework/gojang/app/gojang/http/routes"
	"github.com/gojangframework/gojang/app/gojang/models/db"
	"github.com/gojangframework/gojang/app/gojang/views"
	"github.com/gojangframework/gojang/app/gojang/views/renderers"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func main() {
	access.Register()
	// Load config from .env
	cfg := config.MustLoad()

	// Initialize global logging
	// Use LOG_LEVEL env var or infer from cfg.Debug/ENV
	lvl := ""
	if cfg.Debug {
		lvl = "debug"
	}
	if err := utils.Init(lvl); err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}
	if err := validateRecaptchaConfig(cfg); err != nil {
		utils.Errorf("Invalid reCAPTCHA configuration: %v", err)
		os.Exit(1)
	}
	if recaptchaPartiallyConfigured(cfg) {
		utils.Warnf("reCAPTCHA disabled: configure both RECAPTCHA_SITE_KEY and RECAPTCHA_SECRET_KEY to protect registrations")
	}

	// Setup database
	client, err := db.NewClient(cfg.DatabaseURL)
	if err != nil {
		utils.Errorf("Failed to connect to database: %v", err)
		os.Exit(1)
	}
	defer client.Close()

	if cfg.AutoMigrate {
		if err := db.AutoMigrate(context.Background(), client); err != nil {
			utils.Errorf("Failed to run migrations: %v", err)
			os.Exit(1)
		}
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		err := db.CheckSchema(ctx, client)
		cancel()
		if err != nil {
			utils.Errorf("Database schema check failed: %v", err)
			os.Exit(1)
		}
	}

	changes, err := authz.Sync(context.Background(), client, !cfg.AutoMigrate)
	if err != nil {
		log.Fatalf("permission sync: %v", err)
	}
	if !cfg.AutoMigrate && len(changes) > 0 {
		log.Fatal("pending permissions: run task permissions-sync")
	}
	// Setup session manager
	sessionManager := middleware.NewSessionManager(cfg)

	// Setup email service when SES or SMTP is configured.
	var emailService *utils.EmailService
	sesConfigured := strings.TrimSpace(cfg.AWSSESAccessKeyID) != "" &&
		strings.TrimSpace(cfg.AWSSESSecretAccessKey) != "" &&
		strings.TrimSpace(cfg.AWSSESFromEmail) != ""
	smtpConfigured := strings.TrimSpace(cfg.SMTPHost) != ""
	if sesConfigured || smtpConfigured {
		emailService, err = utils.NewEmailService(utils.EmailConfig{
			SMTPHost:            cfg.SMTPHost,
			SMTPPort:            cfg.SMTPPort,
			SMTPUser:            cfg.SMTPUser,
			SMTPPass:            cfg.SMTPPass,
			FromAddress:         cfg.SMTPFrom,
			FromDisplayName:     cfg.SMTPFromName,
			SESAccessKeyID:      cfg.AWSSESAccessKeyID,
			SESSecretAccessKey:  cfg.AWSSESSecretAccessKey,
			SESRegion:           cfg.AWSSESRegion,
			SESFromEmailAddress: cfg.AWSSESFromEmail,
			SESFromDisplayName:  cfg.AWSSESFromDisplayName,
			MaxSendRate:         cfg.EmailSendRate,
			QueueSize:           cfg.EmailQueueSize,
			WorkerCount:         cfg.EmailWorkerCount,
			SendTimeout:         cfg.EmailSendTimeout,
		})
		if err != nil {
			utils.Errorf("Failed to setup email service: %v", err)
			os.Exit(1)
		}
		defer func() {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := emailService.Shutdown(shutdownCtx); err != nil {
				utils.Warnw("email.shutdown_incomplete", "error", err)
			}
		}()
		utils.Infof("Email service configured with %s provider", emailService.Provider())
	} else {
		utils.Warnf("Email service disabled: SES and SMTP are not configured")
	}

	// Setup renderers
	// Public renderer: Handles public site pages with base.html wrapper
	publicRenderer, err := renderers.NewRenderer(cfg.Debug, renderers.WithSessionManager(sessionManager), renderers.WithGoogleIntegrations(cfg))
	if err != nil {
		utils.Errorf("Failed to setup public renderer: %v", err)
		os.Exit(1)
	}

	// Admin renderer: Handles admin panel (always fragments, no base.html)
	adminRenderer, err := admin.NewAdminRenderer(cfg.Debug)
	if err != nil {
		utils.Errorf("Failed to setup admin renderer: %v", err)
		os.Exit(1)
	}

	// Setup handlers
	recaptchaVerifier := utils.NewRecaptchaVerifier(utils.RecaptchaConfig{
		SiteKey:          cfg.RecaptchaSiteKey,
		SecretKey:        cfg.RecaptchaSecretKey,
		MinScore:         cfg.RecaptchaMinScore,
		AllowedHostnames: recaptchaAllowedHostnames(cfg),
	})
	authHandler := handlers.NewAuthHandler(client, sessionManager, publicRenderer, emailService, cfg.AppBaseURL, cfg.Debug, recaptchaVerifier)
	userHandler := handlers.NewUserHandler(client, publicRenderer)
	postHandler := posts.NewPostHandler(client, publicRenderer)
	pageHandler := pages.NewPageHandler(publicRenderer)

	// Setup admin registry and handler
	adminRegistry := admin.NewRegistry(client)
	// Register models with the admin system
	admin.RegisterModels(adminRegistry)
	adminHandler := admin.NewHandler(adminRegistry, adminRenderer, client)

	// Setup router
	r := chi.NewRouter()

	// Global middleware
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.EnforceHTTPS(cfg))
	r.Use(middleware.SecurityHeaders(cfg))
	r.Use(sessionManager.LoadAndSave)
	r.Use(middleware.LoadUser(sessionManager, client)) // Load user from session on all pages
	r.Use(middleware.CSRF)                             // CSRF protection on all routes

	// Static files (CSS and assets in views/static)
	staticFS, err := fs.Sub(views.StaticFiles, "static")
	if err != nil {
		utils.Errorf("Failed to create static sub-filesystem: %v", err)
		os.Exit(1)
	}
	fileServer := http.FileServer(http.FS(staticFS))
	r.Handle("/static/*", http.StripPrefix("/static", fileServer))

	componentAssets, err := views.NewComponentAssets()
	if err != nil {
		utils.Errorf("Failed to prepare component assets: %v", err)
		os.Exit(1)
	}
	r.Handle("/static/components.css", componentAssets)
	r.Handle("/static/components.js", componentAssets)

	// Admin static files (keep admin assets in admin folder)
	adminFS, err := fs.Sub(admin.ViewFiles, "views")
	if err != nil {
		utils.Errorf("Failed to create admin static sub-filesystem: %v", err)
		os.Exit(1)
	}
	adminFileServer := http.FileServer(http.FS(adminFS))
	r.Handle("/admin/static/*", http.StripPrefix("/admin/static", adminFileServer))

	// Well-known files (security.txt, etc.)
	wellKnownServer := http.FileServer(http.Dir("."))
	r.Handle("/.well-known/*", http.StripPrefix("/", wellKnownServer))

	// Auth routes (must be mounted before "/" to avoid conflicts)
	authLimiter := middleware.AuthRateLimiter()

	// Start cleanup routine for rate limiter (cleanup every 5 minutes)
	cleanupDone := make(chan struct{})
	defer close(cleanupDone)
	go authLimiter.StartCleanupRoutine(5*time.Minute, cleanupDone)

	r.Group(func(auth chi.Router) {
		auth.Get("/login", authHandler.LoginGET)
		auth.With(middleware.RateLimit(authLimiter)).Post("/login", authHandler.LoginPOST)
		auth.Get("/forgot-password", authHandler.ForgotPasswordGET)
		auth.With(middleware.RateLimit(authLimiter)).Post("/forgot-password", authHandler.ForgotPasswordPOST)
		auth.Get("/reset-password", authHandler.ResetPasswordGET)
		auth.With(middleware.RateLimit(authLimiter)).Post("/reset-password", authHandler.ResetPasswordPOST)
		auth.Get("/register", authHandler.RegisterGET)
		auth.With(middleware.RateLimit(authLimiter)).Post("/register", authHandler.RegisterPOST)
		auth.With(middleware.RateLimit(authLimiter)).Post("/logout", authHandler.LogoutPOST)
		auth.Get("/register-verify-email", authHandler.RegisterVerifyEmailGET)
		auth.With(middleware.RateLimit(authLimiter)).Post("/register-send-verification-email", authHandler.RegisterSendVerificationEmailPOST)
		auth.Get("/verify-email", authHandler.VerifyEmailGET)
	})

	// Mount routes (organized by resource)
	r.Mount("/", pages.PageRoutes(pageHandler, sessionManager, client))
	r.Mount("/posts", posts.PostRoutes(postHandler, sessionManager, client))
	r.Mount("/users", routes.UserRoutes(userHandler, sessionManager, client))
	r.Mount("/admin", admin.AdminRoutes(adminHandler, sessionManager, client))

	// 404 handler for unmatched routes
	r.NotFound(pageHandler.NotFound)

	// Start server
	addr := net.JoinHostPort(cfg.DevHost, cfg.Port)
	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		utils.Infof("🚀 Server starting on http://%s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			utils.Errorf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	utils.Infof("🛑 Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		utils.Errorf("Server forced to shutdown: %v", err)
		os.Exit(1)
	}

	utils.Infof("✅ Server stopped")
}

func recaptchaAllowedHostnames(cfg *config.Config) []string {
	if cfg == nil {
		return nil
	}

	hosts := append([]string(nil), cfg.RecaptchaAllowedHostnames...)
	hosts = append(hosts, cfg.AllowedHosts...)
	if appURL, err := url.Parse(strings.TrimSpace(cfg.AppBaseURL)); err == nil && appURL.Hostname() != "" {
		hosts = append(hosts, appURL.Hostname())
	}
	if cfg.Debug {
		hosts = append(hosts, "localhost", "127.0.0.1", "::1")
	}
	return hosts
}

func validateRecaptchaConfig(cfg *config.Config) error {
	if cfg == nil || cfg.Debug || !recaptchaPartiallyConfigured(cfg) {
		return nil
	}
	return fmt.Errorf("configure both RECAPTCHA_SITE_KEY and RECAPTCHA_SECRET_KEY, or leave both empty")
}

func recaptchaPartiallyConfigured(cfg *config.Config) bool {
	if cfg == nil {
		return false
	}
	hasSiteKey := strings.TrimSpace(cfg.RecaptchaSiteKey) != ""
	hasSecretKey := strings.TrimSpace(cfg.RecaptchaSecretKey) != ""
	return hasSiteKey != hasSecretKey
}
