package httpportal_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"buyer-portal/data"
	"buyer-portal/internal/adapters/httpportal"
	"buyer-portal/internal/adapters/jsonorder"
	"buyer-portal/internal/application"
	"buyer-portal/web"
)

func TestPortal(t *testing.T) {
	service := application.New(jsonorder.New(data.Files))
	server, err := httpportal.New(service, web.Files)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path, contentType, contains string
	}{
		{"/?stage=0", "text/html", "Заявка получена"},
		{"/?stage=1", "text/html", "131 786 ₽"},
		{"/?stage=2", "text/html", "Предложение готово"},
		{"/style.css", "text/css", ".sidebar"},
		{"/invoice-demo.pdf", "application/pdf", "%PDF"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			server.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
			}
			if !strings.HasPrefix(rec.Header().Get("Content-Type"), tc.contentType) {
				t.Fatalf("unexpected content type %s", rec.Header().Get("Content-Type"))
			}
			if !strings.Contains(rec.Body.String(), tc.contains) {
				t.Fatalf("missing %q", tc.contains)
			}
		})
	}
}
