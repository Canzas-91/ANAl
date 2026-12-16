package httpapi

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"time"

	"autoeda.local/backend/internal/auth"
)

const sessionLifetime = 12 * time.Hour

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	if !s.limit(w, r, "registration-network", s.clientNetwork(r), 12, 15*time.Minute) {
		return
	}
	var input auth.Registration
	if !readJSON(w, r, &input) {
		return
	}
	session, err := s.auth.Register(r.Context(), input, s.token(r))
	switch {
	case errors.Is(err, auth.ErrInput):
		problem(w, 422, "invalid_registration", "Проверьте имя, почту и пароль. В пароле должно быть от 15 до 128 символов.")
	case errors.Is(err, auth.ErrDuplicate):
		problem(w, 409, "registration_conflict", "Не удалось создать аккаунт с этой почтой. Проверьте адрес или войдите.")
	case err != nil:
		s.unavailable(w, r, err)
	default:
		s.setCookie(w, session.Token)
		send(w, 201, session)
	}
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	network := s.clientNetwork(r)
	if !s.limit(w, r, "login-network", network, 60, 15*time.Minute) {
		return
	}
	var input auth.Credentials
	if !readJSON(w, r, &input) {
		return
	}
	session, err := s.auth.Login(r.Context(), input, s.token(r), network)
	var blocked auth.Throttled
	switch {
	case errors.As(err, &blocked):
		throttle(w, blocked.RetryAfter)
	case errors.Is(err, auth.ErrCredentials):
		problem(w, 401, "invalid_credentials", "Неверная почта или пароль.")
	case err != nil:
		s.unavailable(w, r, err)
	default:
		s.setCookie(w, session.Token)
		send(w, 200, session)
	}
}

func (s *Server) current(w http.ResponseWriter, r *http.Request) {
	session, ok := s.authenticate(w, r, false)
	if ok {
		send(w, 200, session)
	}
}

func (s *Server) profile(w http.ResponseWriter, r *http.Request) {
	session, ok := s.authenticate(w, r, true)
	if !ok {
		return
	}
	var input auth.Profile
	if !readJSON(w, r, &input) {
		return
	}
	user, err := s.auth.Update(r.Context(), session.Token, input)
	switch {
	case errors.Is(err, auth.ErrMissing):
		sessionRequired(w)
	case errors.Is(err, auth.ErrInput):
		problem(w, 422, "invalid_profile", "Проверьте имя, род занятий и длину полей.")
	case err != nil:
		s.unavailable(w, r, err)
	default:
		send(w, 200, user)
	}
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	token := s.token(r)
	if token != "" && !s.validCSRF(w, r, token.CSRF()) {
		return
	}
	if err := s.auth.Logout(r.Context(), token); err != nil {
		s.unavailable(w, r, err)
		return
	}
	s.setCookie(w, "")
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) logoutAll(w http.ResponseWriter, r *http.Request) {
	session, ok := s.authenticate(w, r, true)
	if !ok {
		return
	}
	if err := s.auth.LogoutAll(r.Context(), session.User.ID); err != nil {
		s.unavailable(w, r, err)
		return
	}
	s.setCookie(w, "")
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) authenticate(w http.ResponseWriter, r *http.Request, mutate bool) (auth.Session, bool) {
	session, err := s.auth.Current(r.Context(), s.token(r))
	switch {
	case errors.Is(err, auth.ErrMissing):
		sessionRequired(w)
		return auth.Session{}, false
	case err != nil:
		s.unavailable(w, r, err)
		return auth.Session{}, false
	}
	if mutate && !s.validCSRF(w, r, session.CSRF) {
		return auth.Session{}, false
	}
	return session, true
}

func sessionRequired(w http.ResponseWriter) {
	problem(w, 401, "session_required", "Войдите в аккаунт, чтобы продолжить.")
}

func (s *Server) validCSRF(w http.ResponseWriter, r *http.Request, expected string) bool {
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(expected)) == 1 {
		return true
	}
	problem(w, 403, "csrf_rejected", "Сеанс изменился. Обновите страницу и повторите действие.")
	return false
}

func (s *Server) cookieName() string {
	if s.cfg.SecureCookies {
		return "__Host-autoeda_session"
	}
	return "autoeda_dev_session"
}

func (s *Server) token(r *http.Request) auth.Token {
	cookie, err := r.Cookie(s.cookieName())
	if err != nil {
		return ""
	}
	return auth.ParseToken(cookie.Value)
}

func (s *Server) setCookie(w http.ResponseWriter, token auth.Token) {
	cookie := &http.Cookie{
		Name: s.cookieName(), Value: string(token), Path: "/",
		HttpOnly: true, Secure: s.cfg.SecureCookies, SameSite: http.SameSiteStrictMode,
	}
	if token == "" {
		cookie.MaxAge = -1
		cookie.Expires = time.Unix(1, 0)
	} else {
		cookie.MaxAge = int(sessionLifetime.Seconds())
		cookie.Expires = time.Now().Add(sessionLifetime)
	}
	http.SetCookie(w, cookie)
}
