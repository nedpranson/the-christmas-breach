package user

import "errors"

var (
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrInvalidSession       = errors.New("invalid session")
	ErrInvalidUsername      = errors.New("invalid username")
	ErrInvalidLevel         = errors.New("invalid level")
	ErrInvalidLevelPassword = errors.New("invalid level password")
	ErrUsernameTaken        = errors.New("username already taken")
)
