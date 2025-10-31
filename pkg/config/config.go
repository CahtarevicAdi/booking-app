package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type EmailConfig struct {
	Mode     string
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

type ConferenceConfig struct {
	Name             string
	TotalTickets     uint
	RemainingTickets uint
}

type CORSConfig struct {
	AllowedOrigins []string
}

type Config struct {
	AppEnv     string
	ServerPort string
	DBPath     string
	Email      EmailConfig
	Conference ConferenceConfig
	CORS       CORSConfig
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	appEnv := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	if appEnv == "" {
		appEnv = "dev"
	}

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	_ = viper.ReadInConfig()

	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	cfg := &Config{
		AppEnv:     appEnv,
		ServerPort: viper.GetString("server.port"),
		DBPath:     viper.GetString("database.path"),
		Email: EmailConfig{
			Mode:     pick(viper.GetString("email.mode"), os.Getenv("EMAIL_MODE"), "mock"),
			Host:     pick(viper.GetString("email.host"), os.Getenv("EMAIL_HOST"), "smtp.gmail.com"),
			Port:     viper.GetInt("email.port"),
			Username: pick(viper.GetString("email.username"), os.Getenv("EMAIL_USERNAME"), ""),
			Password: pick(viper.GetString("email.password"), os.Getenv("EMAIL_PASSWORD"), ""),
			From:     pick(viper.GetString("email.from"), os.Getenv("EMAIL_FROM"), ""),
		},
		Conference: ConferenceConfig{
			Name:             viper.GetString("conference.name"),
			TotalTickets:     uint(viper.GetInt("conference.totalTickets")),
			RemainingTickets: uint(viper.GetInt("conference.remainingTickets")),
		},
		CORS: CORSConfig{
			AllowedOrigins: splitCSV(
				pick(
					viper.GetString("cors.allowed_origins"),
					os.Getenv("CORS_ALLOWED_ORIGINS"),
					"http://localhost:3000,http://localhost:8081",
				),
			),
		},
	}

	if cfg.ServerPort == "" {
		cfg.ServerPort = ":8080"
	}
	if cfg.DBPath == "" {
		cfg.DBPath = "booking.db"
	}
	if cfg.Email.Port == 0 {
		cfg.Email.Port = 587
	}
	if cfg.Conference.Name == "" {
		cfg.Conference.Name = "Innovators Meetup 2025"
	}
	if cfg.Conference.TotalTickets == 0 {
		cfg.Conference.TotalTickets = 50
	}
	if cfg.Conference.RemainingTickets == 0 {
		cfg.Conference.RemainingTickets = cfg.Conference.TotalTickets
	}

	if p := strings.TrimSpace(os.Getenv("PORT")); p != "" {
		if !strings.HasPrefix(p, ":") {
			p = ":" + p
		}
		cfg.ServerPort = p
	}

	return cfg, nil
}

func pick(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func splitCSV(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func (c *Config) String() string {
	return fmt.Sprintf("env=%s port=%s db=%s email.mode=%s",
		c.AppEnv, c.ServerPort, c.DBPath, c.Email.Mode)
}
