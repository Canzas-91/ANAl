package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argonMemory  = 64 * 1024
	argonTime    = 3
	argonThreads = 1
	saltSize     = 16
	digestSize   = 32
)

const argonPrefix = "$argon2id$v=19$m=65536,t=3,p=1$"

var ErrBusy = errors.New("authentication busy")

type Passwords struct {
	slots chan struct{}
	dummy string
}

func NewPasswords() *Passwords {
	p := &Passwords{slots: make(chan struct{}, 2)}
	p.dummy = encodePassword("autoeda-dummy-verifier", randomBytes(saltSize))
	return p
}

func (p *Passwords) Hash(ctx context.Context, password string) (string, error) {
	if err := p.acquire(ctx); err != nil {
		return "", err
	}
	defer func() { <-p.slots }()
	return encodePassword(password, randomBytes(saltSize)), nil
}

func (p *Passwords) Verify(ctx context.Context, encoded, password string) (bool, error) {
	if err := p.acquire(ctx); err != nil {
		return false, err
	}
	defer func() { <-p.slots }()
	found := encoded != ""
	if !found {
		encoded = p.dummy
	}
	if !strings.HasPrefix(encoded, argonPrefix) {
		return false, errors.New("unsupported password hash")
	}
	saltText, digestText, ok := strings.Cut(strings.TrimPrefix(encoded, argonPrefix), "$")
	salt, saltErr := base64.RawStdEncoding.DecodeString(saltText)
	expected, digestErr := base64.RawStdEncoding.DecodeString(digestText)
	if !ok || saltErr != nil || digestErr != nil || len(salt) != saltSize || len(expected) != digestSize {
		return false, errors.New("malformed password hash")
	}
	actual := derive(password, salt)
	match := subtle.ConstantTimeCompare(actual, expected) == 1
	return found && match, nil
}

func (p *Passwords) acquire(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case p.slots <- struct{}{}:
		return nil
	default:
		return ErrBusy
	}
}

func encodePassword(password string, salt []byte) string {
	return argonPrefix + base64.RawStdEncoding.EncodeToString(salt) + "$" +
		base64.RawStdEncoding.EncodeToString(derive(password, salt))
}

func derive(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, digestSize)
}

func randomBytes(size int) []byte {
	buffer := make([]byte, size)
	rand.Read(buffer)
	return buffer
}
