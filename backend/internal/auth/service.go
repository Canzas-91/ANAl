package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrMissing     = errors.New("record missing")
	ErrDuplicate   = errors.New("email exists")
	ErrCredentials = errors.New("invalid credentials")
	ErrInput       = errors.New("invalid input")
)

type Throttled struct {
	RetryAfter time.Duration
}

func (Throttled) Error() string { return "login cooldown active" }

const defaultOccupation = "Аналитик данных"

type User struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Company string `json:"company"`
	Role    string `json:"role"`
	Bio     string `json:"bio"`
}

type Profile struct {
	Name    string `json:"name"`
	Company string `json:"company"`
	Role    string `json:"role"`
	Bio     string `json:"bio"`
}

type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Registration struct {
	Credentials
	Name string `json:"name"`
}

type Session struct {
	User  User   `json:"user"`
	CSRF  string `json:"csrf"`
	Token Token  `json:"-"`
}

type Token string

func NewToken() Token {
	return Token(base64.RawURLEncoding.EncodeToString(randomBytes(32)))
}

func ParseToken(value string) Token {
	if len(value) != 43 {
		return ""
	}
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(value)
	if err != nil || len(decoded) != 32 {
		return ""
	}
	return Token(value)
}

func (t Token) Hash() []byte {
	if t == "" {
		return nil
	}
	hash := sha256.Sum256([]byte(t))
	return hash[:]
}

func (t Token) CSRF() string {
	mac := hmac.New(sha256.New, []byte(t))
	mac.Write([]byte("AutoEDA CSRF token v1"))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

type Repository interface {
	Register(context.Context, User, string, []byte, []byte) (User, error)
	ByEmail(context.Context, string) (User, string, error)
	RotateSession(context.Context, string, []byte, []byte, []byte) error
	LoginRetryAfter(context.Context, []byte) (time.Duration, error)
	RecordLoginFailure(context.Context, []byte) error
	SessionUser(context.Context, []byte) (User, error)
	DeleteSession(context.Context, []byte) error
	DeleteUserSessions(context.Context, string) error
	UpdateProfile(context.Context, []byte, Profile) (User, error)
}

type Service struct {
	repo      Repository
	passwords *Passwords
}

func New(repo Repository) *Service {
	return &Service{repo: repo, passwords: NewPasswords()}
}

func (s *Service) Register(ctx context.Context, input Registration, previous Token) (Session, error) {
	email, err := Email(input.Email)
	name := strings.TrimSpace(input.Name)
	if err != nil || !textOK(name, 2, 80, false) || !textOK(input.Password, 15, 128, false) {
		return Session{}, ErrInput
	}
	hash, err := s.passwords.Hash(ctx, input.Password)
	if err != nil {
		return Session{}, err
	}
	token := NewToken()
	user, err := s.repo.Register(ctx, User{Name: name, Email: email, Role: defaultOccupation}, hash, token.Hash(), previous.Hash())
	if err != nil {
		return Session{}, err
	}
	return session(user, token), nil
}

func (s *Service) Login(ctx context.Context, input Credentials, previous Token, network string) (Session, error) {
	email, err := Email(input.Email)
	if err != nil || !textOK(input.Password, 1, 128, false) {
		return Session{}, ErrCredentials
	}
	failureKey := sha256.Sum256([]byte(email + "\x00" + network))
	wait, err := s.repo.LoginRetryAfter(ctx, failureKey[:])
	if err != nil {
		return Session{}, err
	}
	if wait > 0 {
		return Session{}, Throttled{RetryAfter: wait}
	}
	user, hash, err := s.repo.ByEmail(ctx, email)
	if err != nil && !errors.Is(err, ErrMissing) {
		return Session{}, err
	}
	match, err := s.passwords.Verify(ctx, hash, input.Password)
	if err != nil {
		return Session{}, err
	}
	if !match {
		if err := s.repo.RecordLoginFailure(ctx, failureKey[:]); err != nil {
			return Session{}, err
		}
		return Session{}, ErrCredentials
	}
	token := NewToken()
	if err := s.repo.RotateSession(ctx, user.ID, token.Hash(), previous.Hash(), failureKey[:]); err != nil {
		return Session{}, err
	}
	return session(user, token), nil
}

func (s *Service) Current(ctx context.Context, token Token) (Session, error) {
	if token == "" {
		return Session{}, ErrMissing
	}
	user, err := s.repo.SessionUser(ctx, token.Hash())
	if err != nil {
		return Session{}, err
	}
	return session(user, token), nil
}

func (s *Service) Logout(ctx context.Context, token Token) error {
	if token == "" {
		return nil
	}
	return s.repo.DeleteSession(ctx, token.Hash())
}

func (s *Service) LogoutAll(ctx context.Context, userID string) error {
	return s.repo.DeleteUserSessions(ctx, userID)
}

func (s *Service) Update(ctx context.Context, token Token, input Profile) (User, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Company = strings.TrimSpace(input.Company)
	input.Bio = strings.TrimSpace(input.Bio)
	validRole := false
	for _, role := range []string{defaultOccupation, "Data Scientist", "Разработчик", "Студент", "Исследователь", "Другое"} {
		validRole = validRole || input.Role == role
	}
	if !validRole || !textOK(input.Name, 2, 80, false) ||
		!textOK(input.Company, 0, 100, false) || !textOK(input.Bio, 0, 500, true) {
		return User{}, ErrInput
	}
	return s.repo.UpdateProfile(ctx, token.Hash(), input)
}

func Email(raw string) (string, error) {
	value := strings.ToLower(strings.TrimSpace(raw))
	if len(value) > 254 {
		return "", ErrInput
	}
	parsed, err := mail.ParseAddress(value)
	if err != nil || parsed.Name != "" || parsed.Address != value || strings.Count(value, "@") != 1 {
		return "", ErrInput
	}
	return value, nil
}

func session(user User, token Token) Session {
	return Session{User: user, Token: token, CSRF: token.CSRF()}
}

func textOK(text string, min, max int, multiline bool) bool {
	length := utf8.RuneCountInString(text)
	if !utf8.ValidString(text) || length < min || length > max {
		return false
	}
	for _, r := range text {
		if unicode.IsControl(r) && !(multiline && (r == '\n' || r == '\r' || r == '\t')) {
			return false
		}
	}
	return true
}
