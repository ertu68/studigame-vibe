// Package web renders html/template templates embedded at build time.
package web

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"studigame/internal/game"
)

//go:embed all:templates all:components
var templateFS embed.FS

var funcs = template.FuncMap{
	"dict":      dict,
	"cents":     FormatCents,
	"ects":      FormatECTS,
	"icon":      icon,
	"avatar":    avatar,
	"container": container,
	"face":      func(s string) int64 { return int64(len(s)) },
	"rank":      func(i int) int { return i + 1 },
	"title":     game.DegreeTitle,
}

// Each page is parsed together with the shared layout and components as its own
// template set, so every page's "content" block stays scoped to that page.
var pageTemplates = mustParsePages()

func mustParsePages() map[string]*template.Template {
	entries, err := fs.Glob(templateFS, "templates/*.html")
	if err != nil {
		panic(err)
	}
	out := make(map[string]*template.Template, len(entries))
	for _, path := range entries {
		out[strings.TrimPrefix(path, "templates/")] = template.Must(
			template.New("").Funcs(funcs).ParseFS(templateFS, "components/*.html", path))
	}
	return out
}

// Render writes a page with status 200.
func Render(w http.ResponseWriter, page string, data any) {
	RenderStatus(w, http.StatusOK, page, data)
}

// RenderStatus renders into a buffer first, so a template error becomes a clean
// 500 and never half a page.
func RenderStatus(w http.ResponseWriter, status int, page string, data any) {
	var buf bytes.Buffer
	t, ok := pageTemplates[page]
	if !ok {
		slog.Error("Unknown template", "page", page)
		http.Error(w, "interner Fehler", http.StatusInternalServerError)
		return
	}
	if err := t.ExecuteTemplate(&buf, "layout", data); err != nil {
		slog.Error("Template failed", "page", page, "error", err)
		http.Error(w, "interner Fehler", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

// dict creates a map from a list of key-value pairs.
func dict(values ...any) (map[string]any, error) {
	if len(values)%2 != 0 {
		return nil, fmt.Errorf("dict: odd number of arguments: %d", len(values))
	}

	result := make(map[string]any, len(values)/2)
	for i := 0; i < len(values); i += 2 {
		key, ok := values[i].(string)
		if !ok {
			return nil, fmt.Errorf("dict: key argument %d must be a string", i)
		}
		result[key] = values[i+1]
	}
	return result, nil
}

// FormatCents renders cents as German currency, e.g. 123456 -> "1.234,56 €".
// It is the single formatter for money, used by Go handlers and templates.
func FormatCents(cents int) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	euros := strconv.Itoa(cents / 100)
	for i := len(euros) - 3; i > 0; i -= 3 {
		euros = euros[:i] + "." + euros[i:]
	}
	return fmt.Sprintf("%s%s,%02d \u20ac", sign, euros, cents%100)
}

// FormatECTS renders hundredths of a point in German notation, e.g. 1250 ->
// "12,5".
func FormatECTS(hundredths int) string {
	return strings.Replace(strconv.FormatFloat(float64(hundredths)/100, 'f', -1, 64), ".", ",", 1)
}
