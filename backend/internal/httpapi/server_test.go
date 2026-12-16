package httpapi

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"autoeda.local/backend/internal/auth"
	"autoeda.local/backend/internal/config"
)

type testBackend struct {
	Backend
	token       auth.Token
	updateError error
	updated     bool
	readyError  error
	rateWait    time.Duration
}

func (b *testBackend) SessionUser(_ context.Context, hash []byte) (auth.User, error) {
	if string(hash) != string(b.token.Hash()) || b.token == "" {
		return auth.User{}, auth.ErrMissing
	}
	return auth.User{ID: "account", Name: "Analyst"}, nil
}

func (b *testBackend) UpdateProfile(_ context.Context, hash []byte, profile auth.Profile) (auth.User, error) {
	if string(hash) != string(b.token.Hash()) {
		return auth.User{}, auth.ErrMissing
	}
	b.updated = true
	return auth.User{ID: "account", Name: profile.Name}, b.updateError
}

func (b *testBackend) Ready(context.Context) error { return b.readyError }

func (b *testBackend) Allow(context.Context, string, string, int, time.Duration) (time.Duration, error) {
	return b.rateWait, nil
}

func (b *testBackend) TouchSession(context.Context, []byte) error { return nil }

const testOrigin = "https://autoeda.example.test"

func newTestServer(b *testBackend) http.Handler {
	return New(b, config.Config{Origin: testOrigin, SecureCookies: true}, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestProfileRequiresValidSessionAndCSRFThroughWrite(t *testing.T) {
	backend := &testBackend{token: auth.NewToken()}
	server := newTestServer(backend)
	cases := []struct {
		name, origin, csrf string
		validSession       bool
		writeErr           error
		want               int
		updated            bool
	}{
		{"wrong origin", "https://outside.test", backend.token.CSRF(), true, nil, 403, false},
		{"expired", testOrigin, backend.token.CSRF(), false, nil, 401, false},
		{"missing CSRF", testOrigin, "", true, nil, 403, false},
		{"revoked before database write", testOrigin, backend.token.CSRF(), true, auth.ErrMissing, 401, true},
		{"valid", testOrigin, backend.token.CSRF(), true, nil, 200, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			backend.updated, backend.updateError = false, tc.writeErr
			request := httptest.NewRequest(http.MethodPatch, "/api/v1/profile",
				strings.NewReader(`{"name":"Новый профиль","company":"","role":"Студент","bio":""}`))
			mutation(request, tc.origin, tc.csrf, "application/json")
			if tc.validSession {
				request.AddCookie(&http.Cookie{Name: "__Host-autoeda_session", Value: string(backend.token)})
			}
			response := httptest.NewRecorder()
			server.ServeHTTP(response, request)
			if response.Code != tc.want || backend.updated != tc.updated {
				t.Fatalf("status %d/%d, update called %t/%t", response.Code, tc.want, backend.updated, tc.updated)
			}
		})
	}
}

func TestAnalysisPreviewAndLegacyMode(t *testing.T) {
	backend := &testBackend{token: auth.NewToken()}
	server := newTestServer(backend)
	var csv strings.Builder
	csv.WriteString("Name;Revenue, RUB\n")
	for i := range 40 {
		fmt.Fprintf(&csv, "person-%02d;%d\n", i, i)
	}
	for _, tc := range []struct {
		query string
		want  int
		end   string
	}{
		{"?view=preview&delimiter=auto", 200, "person-19"},
		{"?delimiter=semicolon", 200, "person-39"},
		{"?delimiter=invalid", 400, ""},
	} {
		request := httptest.NewRequest(http.MethodPost, "/api/v1/analysis"+tc.query, strings.NewReader(csv.String()))
		mutation(request, testOrigin, backend.token.CSRF(), "text/csv")
		request.AddCookie(&http.Cookie{Name: "__Host-autoeda_session", Value: string(backend.token)})
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		body := response.Body.String()
		if response.Code != tc.want || !strings.Contains(body, tc.end) {
			t.Fatalf("unexpected analysis response %d: %s", response.Code, body)
		}
		if strings.Contains(tc.query, "preview") && (strings.Contains(body, "person-20") ||
			!strings.Contains(body, `"delimiter":"semicolon"`) || !strings.Contains(body, `"rows":40`)) {
			t.Fatal("preview was not bounded or lost report metadata")
		}
	}
}

func TestRetryAfterAndMetrics(t *testing.T) {
	backend := &testBackend{rateWait: 41*time.Second + time.Millisecond}
	server := newTestServer(backend)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader("{}"))
	mutation(request, testOrigin, "", "application/json")
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != 429 || response.Header().Get("Retry-After") != "42" {
		t.Fatalf("unexpected rate limit: %d %v", response.Code, response.Header())
	}
	metrics := httptest.NewRecorder()
	server.ServeHTTP(metrics, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if metrics.Code != 200 || !strings.Contains(metrics.Body.String(), `autoeda_http_requests_total{route="POST /api/v1/auth/login",status="429"} 1`) {
		t.Fatal("HTTP status was not recorded")
	}
}

func mutation(r *http.Request, origin, csrf, mediaType string) {
	r.Header.Set("Origin", origin)
	r.Header.Set("X-AutoEDA-Request", "1")
	r.Header.Set("Content-Type", mediaType)
	r.Header.Set("X-CSRF-Token", csrf)
}

func BenchmarkAnalysisHTTP(b *testing.B) {
	var csv strings.Builder
	const columns = 12
	for j := range columns {
		if j > 0 {
			csv.WriteByte(',')
		}
		csv.WriteString("col")
		csv.WriteString(strconv.Itoa(j))
	}
	csv.WriteByte('\n')
	for i := range 50_000 {
		for j := range columns {
			if j > 0 {
				csv.WriteByte(',')
			}
			csv.WriteString(strconv.Itoa(i * (j + 1) % 38761))
		}
		csv.WriteByte('\n')
	}
	for _, view := range []string{"full", "preview"} {
		b.Run(view, func(b *testing.B) {
			backend := &testBackend{token: auth.NewToken()}
			server := newTestServer(backend)
			path := "/api/v1/analysis"
			if view == "preview" {
				path += "?view=preview"
			}
			var size int
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(csv.String()))
				mutation(request, testOrigin, backend.token.CSRF(), "text/csv")
				request.AddCookie(&http.Cookie{Name: "__Host-autoeda_session", Value: string(backend.token)})
				response := httptest.NewRecorder()
				server.ServeHTTP(response, request)
				if response.Code != 200 {
					b.Fatalf("analysis failed: %d", response.Code)
				}
				size = response.Body.Len()
			}
			b.ReportMetric(float64(size), "response-bytes")
		})
	}
}
