package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"time"

	"autoeda.local/backend/internal/auth"
	"autoeda.local/backend/internal/config"
	"github.com/jackc/pgx/v5/pgconn"
)

type Backend interface {
	auth.Repository
	TouchSession(context.Context, []byte) error
	Ready(context.Context) error
	Allow(context.Context, string, string, int, time.Duration) (time.Duration, error)
}

type Server struct {
	db       Backend
	auth     *auth.Service
	cfg      config.Config
	log      *slog.Logger
	analysis chan struct{}
	metrics  telemetry
}

func New(db Backend, cfg config.Config, log *slog.Logger) http.Handler {
	s := &Server{db: db, auth: auth.New(db), cfg: cfg, log: log, analysis: make(chan struct{}, 2), metrics: newTelemetry()}
	routes := http.NewServeMux()
	routes.HandleFunc("GET /livez", s.live)
	routes.HandleFunc("GET /readyz", s.ready)
	routes.Handle("GET /metrics", s.metrics.handler)
	routes.HandleFunc("POST /api/v1/auth/register", s.register)
	routes.HandleFunc("POST /api/v1/auth/login", s.login)
	routes.HandleFunc("GET /api/v1/auth/session", s.current)
	routes.HandleFunc("POST /api/v1/auth/logout", s.logout)
	routes.HandleFunc("POST /api/v1/auth/logout-all", s.logoutAll)
	routes.HandleFunc("PATCH /api/v1/profile", s.profile)
	routes.HandleFunc("POST /api/v1/analysis", s.analyze)
	routes.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		problem(w, 404, "not_found", "Маршрут не найден.")
	})
	return s.guard(routes)
}

type response struct {
	http.ResponseWriter
	status   int
	writeErr bool
}

func (w *response) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
		w.ResponseWriter.WriteHeader(status)
	}
}

func (w *response) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	n, err := w.ResponseWriter.Write(data)
	w.writeErr = w.writeErr || err != nil
	return n, err
}

type requestIDKey struct{}

func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, r *http.Request) {
		start := time.Now()
		w := &response{ResponseWriter: writer}
		var id [12]byte
		rand.Read(id[:])
		requestID := hex.EncodeToString(id[:])
		w.Header().Set("X-Request-ID", requestID)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		if s.cfg.SecureCookies {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		}
		ctx, cancel := context.WithTimeout(context.WithValue(r.Context(), requestIDKey{}, requestID), 25*time.Second)
		defer cancel()
		r = r.WithContext(ctx)
		defer func() {
			if failure := recover(); failure != nil {
				s.log.Error("request panic", "request_id", requestID)
				if w.status != 0 {
					panic(http.ErrAbortHandler)
				}
				problem(w, 500, "internal_error", "Произошла ошибка сервера.")
			}
			if w.writeErr {
				s.metrics.writeErrors.Inc()
			}
			if !healthPath(r) {
				s.metrics.observe(r.Pattern, w.status, time.Since(start))
				s.log.Info("request", "request_id", requestID, "route", r.Pattern,
					"status", w.status, "duration_ms", time.Since(start).Milliseconds())
			}
		}()

		switch r.Method {
		case http.MethodGet, http.MethodHead:
		default:
			if r.Header.Get("Origin") != s.cfg.Origin || r.Header.Get("X-AutoEDA-Request") != "1" {
				problem(w, 403, "origin_rejected", "Запрос отклонён. Откройте приложение по его основному адресу.")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func healthPath(r *http.Request) bool {
	return r.URL.Path == "/livez" || r.URL.Path == "/readyz" || r.URL.Path == "/metrics"
}

func (s *Server) live(w http.ResponseWriter, _ *http.Request) {
	send(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2500*time.Millisecond)
	defer cancel()
	if err := s.db.Ready(ctx); err != nil {
		problem(w, 503, "not_ready", "Сервис временно недоступен.")
		return
	}
	send(w, 200, map[string]string{"status": "ready"})
}

func readJSON(w http.ResponseWriter, r *http.Request, destination any) bool {
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != "application/json" {
		problem(w, 415, "media_type", "Ожидается запрос в формате JSON.")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err = decoder.Decode(destination)
	if err == nil {
		if err = decoder.Decode(new(any)); err == io.EOF {
			return true
		}
	}
	var limit *http.MaxBytesError
	if errors.As(err, &limit) {
		problem(w, 413, "body_too_large", "Запрос слишком большой.")
	} else {
		problem(w, 400, "invalid_json", "Некорректный запрос JSON.")
	}
	return false
}

func send(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	// All report numbers are checked or bounded before encoding.
	_ = json.NewEncoder(w).Encode(value)
}

func problem(w http.ResponseWriter, status int, code, message string) {
	send(w, status, struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}{code, message})
}

func (s *Server) unavailable(w http.ResponseWriter, r *http.Request, err error) {
	w.Header().Set("Retry-After", "3")
	reason := "dependency_unavailable"
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, context.Canceled):
		reason = "request_cancelled"
	case errors.Is(err, context.DeadlineExceeded):
		reason = "deadline"
	case errors.Is(err, auth.ErrBusy):
		reason = "password_worker_busy"
	case errors.As(err, &pgErr):
		reason = pgErr.Code
	}
	s.log.Warn("operation unavailable", "request_id", r.Context().Value(requestIDKey{}), "route", r.Pattern, "reason", reason)
	problem(w, 503, "unavailable", "Сервис временно недоступен. Повторите попытку.")
}

func (s *Server) limit(w http.ResponseWriter, r *http.Request, scope, key string, max int, window time.Duration) bool {
	wait, err := s.db.Allow(r.Context(), scope, key, max, window)
	if err != nil {
		s.unavailable(w, r, err)
		return false
	}
	if wait > 0 {
		throttle(w, wait)
		return false
	}
	return true
}

func throttle(w http.ResponseWriter, wait time.Duration) {
	seconds := (wait + time.Second - 1) / time.Second
	w.Header().Set("Retry-After", strconv.FormatInt(int64(seconds), 10))
	problem(w, 429, "rate_limit", "Слишком много запросов. Попробуйте позже.")
}

func (s *Server) clientNetwork(r *http.Request) string {
	address, _, _ := net.SplitHostPort(r.RemoteAddr)
	if s.cfg.TrustGateway {
		address = r.Header.Get("X-AutoEDA-Client-IP")
	}
	ip, err := netip.ParseAddr(address)
	if err != nil {
		return "unknown"
	}
	ip = ip.Unmap().WithZone("")
	if ip.Is6() {
		return netip.PrefixFrom(ip, 64).Masked().String()
	}
	return ip.String()
}
