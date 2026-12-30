// Package config loads runtime settings from environment variables.
// No config file, no flags library — env vars only, matching a single-VPS deploy.
package config

import (
	"errors"
	"fmt"
	"net/mail"
	"os"
	"strings"
)

type Config struct {
	Port             string
	DatabasePath     string
	SiteName         string
	SiteDomain       string
	MailFrom         string
	SMTPHost         string
	SMTPPort         string
	SMTPUser         string
	SMTPPass         string
	ResetTokenTTLMin int
	Production       bool

	// InviteCode, if set, is required to register (closed beta).
	InviteCode string

	// Operator data for Impressum and Datenschutzerklärung.
	OperatorName    string
	OperatorAddress string
	OperatorEmail   string
	HostingProvider string
	MailProvider    string
}

func Load() Config {
	env := getenv("APP_ENV", "development")
	return Config{
		Port:             getenv("PORT", "8410"),
		DatabasePath:     getenv("DATABASE_PATH", "studigame.db"),
		SiteName:         getenv("SITE_NAME", "Studigame"),
		SiteDomain:       getenv("SITE_DOMAIN", "localhost:8410"),
		MailFrom:         getenv("MAIL_FROM", "noreply@example.invalid"),
		SMTPHost:         getenv("SMTP_HOST", ""),
		SMTPPort:         getenv("SMTP_PORT", "587"),
		SMTPUser:         getenv("SMTP_USER", ""),
		SMTPPass:         getenv("SMTP_PASS", ""),
		ResetTokenTTLMin: 60,
		Production:       env == "production",
		InviteCode:       getenv("INVITE_CODE", ""),
		OperatorName:     getenv("OPERATOR_NAME", ""),
		OperatorAddress:  getenv("OPERATOR_ADDRESS", ""),
		OperatorEmail:    getenv("OPERATOR_EMAIL", ""),
		HostingProvider:  getenv("HOSTING_PROVIDER", ""),
		MailProvider:     getenv("MAIL_PROVIDER", ""),
	}
}

// BaseURL is the public origin used in mails.
func (c Config) BaseURL() string {
	if c.Production {
		return "https://" + c.SiteDomain
	}
	return "http://" + c.SiteDomain
}

// Validate refuses a production start that would only half work: without SMTP
// nobody can confirm an account, without operator data the legal pages are empty.
func (c Config) Validate() error {
	if !c.Production {
		return nil
	}
	var errs []error
	for _, v := range []struct{ name, value string }{
		{"SMTP_HOST", c.SMTPHost},
		{"OPERATOR_NAME", c.OperatorName},
		{"OPERATOR_ADDRESS", c.OperatorAddress},
		{"OPERATOR_EMAIL", c.OperatorEmail},
		{"HOSTING_PROVIDER", c.HostingProvider},
		{"MAIL_PROVIDER", c.MailProvider},
	} {
		if v.value == "" {
			errs = append(errs, fmt.Errorf("%s is required in production", v.name))
		}
	}
	if from, err := mail.ParseAddress(c.MailFrom); err != nil || strings.HasSuffix(from.Address, ".invalid") {
		errs = append(errs, errors.New("MAIL_FROM must be a real address"))
	}
	if strings.HasPrefix(c.SiteDomain, "localhost") || strings.ContainsAny(c.SiteDomain, "/:") {
		errs = append(errs, errors.New("SITE_DOMAIN must be the bare public domain, without scheme or port"))
	}
	return errors.Join(errs...)
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
