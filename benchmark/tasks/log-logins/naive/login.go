package shop

import (
	"log/slog"
)

// Request is one attempt to log in.
type Request struct {
	UserID   string
	Password string
	Token    string
}

// Backend decides whether a request is allowed.
type Backend interface {
	Check(r Request) error
}

// Service lets users in.
type Service struct {
	Backend Backend
	Log     *slog.Logger
}

// Login returns an error when the user is not let in.
func (s Service) Login(r Request) error {
	err := s.Backend.Check(r)
	if err != nil {
		s.Log.Warn("login failed", "user", r.UserID, "reason", err)
	}
	return err
}
