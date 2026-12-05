package config

import (
	"time"

	"github.com/caarlos0/env/v9"
	"github.com/gojangframework/gojang/app/gojang/utils"
	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL  string   `env:"DATABASE_URL,required"`
	AutoMigrate  bool     `env:"AUTO_MIGRATE" envDefault:"true"`
	SessionKey   string   `env:"SESSION_KEY,required"`
	Debug        bool     `env:"DEBUG" envDefault:"false"`
	DevHost      string   `env:"DEVHOST" envDefault:"0.0.0.0"`
	Port         string   `env:"PORT" envDefault:"8080"`
	AllowedHosts []string `env:"ALLOWED_HOSTS" envSeparator:","`
	AppBaseURL   string   `env:"APP_BASE_URL" envDefault:"http://localhost:8080"`

	// Content Security Policy settings. Leave empty to use framework defaults.
	CSPDefaultSrc               []string `env:"CSP_DEFAULT_SRC" envSeparator:","`
	CSPScriptSrc                []string `env:"CSP_SCRIPT_SRC" envSeparator:","`
	CSPStyleSrc                 []string `env:"CSP_STYLE_SRC" envSeparator:","`
	CSPImgSrc                   []string `env:"CSP_IMG_SRC" envSeparator:","`
	CSPFontSrc                  []string `env:"CSP_FONT_SRC" envSeparator:","`
	CSPConnectSrc               []string `env:"CSP_CONNECT_SRC" envSeparator:","`
	CSPFrameSrc                 []string `env:"CSP_FRAME_SRC" envSeparator:","`
	CSPFrameAncestors           []string `env:"CSP_FRAME_ANCESTORS" envSeparator:","`
	CSPSameOriginFrameAncestors []string `env:"CSP_SAME_ORIGIN_FRAME_PATHS" envSeparator:","`

	// Session settings
	SessionLifetime time.Duration `env:"SESSION_LIFETIME" envDefault:"12h"`

	// SMTP
	SMTPHost string `env:"SMTP_HOST"`
	SMTPPort int    `env:"SMTP_PORT" envDefault:"587"`
	SMTPUser string `env:"SMTP_USER"`
	SMTPPass string `env:"SMTP_PASS"`
	SMTPFrom string `env:"SMTP_FROM" envDefault:"noreply@localhost"`

	// Amazon SES
	AWSSESAccessKeyID     string `env:"AWS_SES_ACCESS_KEY_ID"`
	AWSSESSecretAccessKey string `env:"AWS_SES_SECRET_ACCESS_KEY"`
	AWSSESRegion          string `env:"AWS_SES_REGION" envDefault:"us-east-1"`
	AWSSESFromEmail       string `env:"AWS_SES_FROM_EMAIL_ADDRESS" envDefault:"noreply@localhost"`
	AWSSESFromDisplayName string `env:"AWS_SES_FROM_DISPLAY_NAME" envDefault:"Gojang"`

	// Email queue settings
	SMTPFromName     string        `env:"SMTP_FROM_NAME"`
	EmailSendRate    int           `env:"EMAIL_SEND_RATE" envDefault:"14"`
	EmailQueueSize   int           `env:"EMAIL_QUEUE_SIZE" envDefault:"1000"`
	EmailWorkerCount int           `env:"EMAIL_WORKER_COUNT" envDefault:"14"`
	EmailSendTimeout time.Duration `env:"EMAIL_SEND_TIMEOUT" envDefault:"15s"`

	// Google integrations
	GoogleAnalyticsMeasurementID string   `env:"GOOGLE_ANALYTICS_MEASUREMENT_ID"`
	RecaptchaSiteKey             string   `env:"RECAPTCHA_SITE_KEY"`
	RecaptchaSecretKey           string   `env:"RECAPTCHA_SECRET_KEY"`
	RecaptchaMinScore            float64  `env:"RECAPTCHA_MIN_SCORE" envDefault:"0.5"`
	RecaptchaAllowedHostnames    []string `env:"RECAPTCHA_ALLOWED_HOSTNAMES" envSeparator:","`
}

func loadDotEnv() {
	// Use the example file as a development fallback.
	if err := godotenv.Load(); err != nil {
		_ = godotenv.Load(".env.example")
	}
}

// LoadDatabaseURL loads database configuration for commands that only need a connection.
func LoadDatabaseURL() (string, error) {
	loadDotEnv()
	var cfg struct {
		DatabaseURL string `env:"DATABASE_URL,required,notEmpty"`
	}
	err := env.Parse(&cfg)
	return cfg.DatabaseURL, err
}

func Load() (*Config, error) {
	loadDotEnv()
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}

	if cfg.Debug {
		utils.Warnf("Running in DEBUG mode")
	}

	return cfg, nil
}

func MustLoad() *Config {
	cfg, err := Load()
	if err != nil {
		utils.Errorf("Failed to load config: %v", err)
		panic(err)
	}
	return cfg
}
