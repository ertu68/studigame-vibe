package auth

import (
	"encoding/base64"
	"io"
	"mime"
	"net/mail"
	"strings"
	"testing"
	"time"
)

func TestBuildMessageIsReadableMail(t *testing.T) {
	from := &mail.Address{Name: "Studigame", Address: "noreply@example.com"}
	to := &mail.Address{Address: "jörg@example.com"}
	body := strings.Repeat("Bestätige dein Konto. ", 20)
	raw, err := buildMessage(from, to, "Bestätige deine E-Mail", body, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	msg, err := mail.ReadMessage(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatalf("not a valid mail: %v", err)
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
	if err != nil || subject != "Bestätige deine E-Mail" {
		t.Fatalf("subject: %q %v", subject, err)
	}
	for _, h := range []string{"Date", "Message-ID", "MIME-Version", "Content-Type"} {
		if msg.Header.Get(h) == "" {
			t.Errorf("missing header %s", h)
		}
	}
	got, err := io.ReadAll(base64.NewDecoder(base64.StdEncoding, msg.Body))
	if err != nil || string(got) != body {
		t.Fatalf("body changed: %q %v", got, err)
	}
}
