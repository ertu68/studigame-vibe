package config

import (
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	if err := (Config{}).Validate(); err != nil {
		t.Fatalf("development must start without settings: %v", err)
	}
	ok := Config{
		Production: true, SiteDomain: "studigame.example", MailFrom: "Studigame <noreply@studigame.example>",
		SMTPHost: "smtp.example", OperatorName: "A", OperatorAddress: "B", OperatorEmail: "c@example.com",
		HostingProvider: "H", MailProvider: "M",
	}
	if err := ok.Validate(); err != nil {
		t.Fatalf("complete config rejected: %v", err)
	}
	for name, change := range map[string]func(*Config){
		"SMTP_HOST":      func(c *Config) { c.SMTPHost = "" },
		"OPERATOR_EMAIL": func(c *Config) { c.OperatorEmail = "" },
		"SITE_DOMAIN":    func(c *Config) { c.SiteDomain = "studigame.example:8080" },
		"MAIL_FROM":      func(c *Config) { c.MailFrom = "noreply@example.invalid" },
	} {
		c := ok
		change(&c)
		if err := c.Validate(); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}
