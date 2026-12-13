package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/flthibaud/clean-mails/internal/config"
)

type fakeDB struct{ err error }

func (f fakeDB) PingContext(context.Context) error { return f.err }

var testAssets = fstest.MapFS{
	"index.html":        {Data: []byte("<html>app</html>")},
	"assets/app-123.js": {Data: []byte("console.log(1)")},
}

func newTestServer(db Pinger, assets fstest.MapFS) http.Handler {
	cfg := config.Config{
		BaseURL: "http://localhost:3000",
		Google:  config.OAuthClient{ClientID: "id", ClientSecret: "secret"},
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(cfg, db, "test", assets, log).Handler()
}

func do(t *testing.T, h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		rec := do(t, newTestServer(fakeDB{}, testAssets), httptest.NewRequest("GET", "/api/health", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d", rec.Code)
		}
		var body HealthResponse
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		want := HealthResponse{Status: "ok", Version: "test", Database: true,
			Providers: ProvidersStatus{Gmail: true, Outlook: false}}
		if body != want {
			t.Fatalf("got %+v, want %+v", body, want)
		}
	})

	t.Run("database down", func(t *testing.T) {
		rec := do(t, newTestServer(fakeDB{err: errors.New("boom")}, testAssets),
			httptest.NewRequest("GET", "/api/health", nil))
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status %d", rec.Code)
		}
	})
}

func TestUnknownAPIRouteIsJSON404(t *testing.T) {
	rec := do(t, newTestServer(fakeDB{}, testAssets), httptest.NewRequest("GET", "/api/nope", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("content-type %q", ct)
	}
}

func TestCSRF(t *testing.T) {
	h := newTestServer(fakeDB{}, testAssets)

	cases := []struct {
		name       string
		header     string
		origin     string
		wantStatus int
	}{
		{"missing header", "", "", http.StatusForbidden},
		{"foreign origin", "clean-mails", "https://evil.example", http.StatusForbidden},
		{"same origin", "clean-mails", "http://localhost:3000", http.StatusNotFound},
		{"no origin", "clean-mails", "", http.StatusNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/api/anything", nil)
			if tc.header != "" {
				req.Header.Set(CSRFHeader, tc.header)
			}
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			// 404 means the request went through the CSRF check.
			if rec := do(t, h, req); rec.Code != tc.wantStatus {
				t.Fatalf("status %d, want %d", rec.Code, tc.wantStatus)
			}
		})
	}
}

func TestSPA(t *testing.T) {
	h := newTestServer(fakeDB{}, testAssets)

	t.Run("client route falls back to index", func(t *testing.T) {
		rec := do(t, h, httptest.NewRequest("GET", "/newsletters", nil))
		if rec.Code != http.StatusOK || rec.Body.String() != "<html>app</html>" {
			t.Fatalf("status %d body %q", rec.Code, rec.Body.String())
		}
		if rec.Header().Get("Cache-Control") != "no-cache" {
			t.Fatal("index.html must not be cached")
		}
	})

	t.Run("fingerprinted asset is cached", func(t *testing.T) {
		rec := do(t, h, httptest.NewRequest("GET", "/assets/app-123.js", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d", rec.Code)
		}
		if !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
			t.Fatal("assets should be immutable")
		}
	})

	t.Run("security headers", func(t *testing.T) {
		rec := do(t, h, httptest.NewRequest("GET", "/", nil))
		if rec.Header().Get("Referrer-Policy") != "no-referrer" {
			t.Fatal("missing Referrer-Policy")
		}
		if rec.Header().Get("Content-Security-Policy") == "" {
			t.Fatal("missing CSP")
		}
	})

	t.Run("front not built", func(t *testing.T) {
		rec := do(t, newTestServer(fakeDB{}, fstest.MapFS{}), httptest.NewRequest("GET", "/", nil))
		if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "make web") {
			t.Fatalf("status %d body %q", rec.Code, rec.Body.String())
		}
	})
}
