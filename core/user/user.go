package user

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/mattn/go-sqlite3"
	"github.com/nedpranson/the-christmas-breach/core/db"
	"github.com/nedpranson/the-christmas-breach/core/util"
	"golang.org/x/crypto/bcrypt"
)

const (
	LevelPasswordLen = sha256.Size * 2
	LevelCount       = 10
)

type User struct {
	ID              int64
	Username        string
	Seed            int64
	CompletedLevels uint16
	CreatedAt       time.Time
}

type CreateUserParams struct {
	Username string
	Password string
}

const (
	MinUsernameLength = 1
	MaxUsernameLength = 32

	MinPasswordLength = 8
	MaxPasswordLength = 72
)

func Create(ctx context.Context, p *CreateUserParams) (*User, error) {
	if err := ValidateUsername(p.Username); err != nil {
		return nil, err
	}

	seed := binary.LittleEndian.Uint64(util.CryptoRandomBytes(8))
	hash, err := bcrypt.GenerateFromPassword([]byte(p.Password), bcrypt.DefaultCost)

	if err != nil {
		return nil, err
	}

	user, err := db.GetQueries().CreateUser(ctx, db.CreateUserParams{
		Username:     p.Username,
		PasswordHash: string(hash),
		Seed:         int64(seed),
	})

	if err, ok := errors.AsType[sqlite3.Error](err); ok {
		if err.ExtendedCode == sqlite3.ErrConstraintUnique && strings.Contains(err.Error(), "users.username") {
			return nil, ErrUsernameTaken
		}
	}

	if err != nil {
		return nil, err
	}

	return &User{
		ID:              user.ID,
		Username:        user.Username,
		Seed:            user.Seed,
		CompletedLevels: uint16(user.CompletedLevels),
		CreatedAt:       user.CreatedAt,
	}, nil
}

type Credentials struct {
	Username string
	Password string
}

var dummyPasswordHash, _ = bcrypt.GenerateFromPassword([]byte("dumdum"), bcrypt.DefaultCost)

func FromCredentials(ctx context.Context, creds *Credentials) (*User, error) {
	user, err := db.GetQueries().GetUserByUsername(ctx, creds.Username)
	if err == sql.ErrNoRows {
		bcrypt.CompareHashAndPassword(dummyPasswordHash, []byte(creds.Password))
		return nil, ErrInvalidCredentials
	}

	if err != nil {
		return nil, err
	}

	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(creds.Password)) != nil {
		return nil, ErrInvalidCredentials
	}

	return &User{
		ID:              user.ID,
		Username:        user.Username,
		Seed:            user.Seed,
		CompletedLevels: uint16(user.CompletedLevels),
		CreatedAt:       user.CreatedAt,
	}, nil
}

func FromSession(ctx context.Context, session string) (*User, error) {
	user, err := db.GetQueries().GetUserFromSession(ctx, util.HashToken(session))
	if err == sql.ErrNoRows {
		return nil, ErrInvalidSession
	}

	if err != nil {
		return nil, err
	}

	return &User{
		ID:              user.ID,
		Username:        user.Username,
		Seed:            user.Seed,
		CompletedLevels: uint16(user.CompletedLevels),
		CreatedAt:       user.CreatedAt,
	}, nil
}

func (u *User) CreateSession(ctx context.Context) (db.Session, error) {
	bytes := util.CryptoRandomBytes(32)
	token := hex.EncodeToString(bytes)

	session, err := db.GetQueries().CreateSession(ctx, db.CreateSessionParams{
		Token:     util.HashToken(token),
		UserID:    u.ID,
		ExpiresAt: time.Now().UTC().AddDate(0, 0, 14), // 2 weeks
	})

	if err != nil {
		return db.Session{}, err
	}

	session.Token = token
	return session, nil
}

func (u *User) IsLevelCompleted(level int) bool {
	if level < 1 || level > LevelCount {
		return false
	}

	return (u.CompletedLevels & uint16(1<<(level-1))) != 0
}

func (u *User) GenerateLevelPassword(level int) string {
	var key [8]byte
	binary.LittleEndian.PutUint64(key[:], uint64(u.Seed))

	mac := hmac.New(sha256.New, key[:])
	mac.Write([]byte{byte(level)})

	return hex.EncodeToString(mac.Sum(nil))
}

func (u *User) SolveLevel(ctx context.Context, level int, password string) error {
	if level < 1 || level > LevelCount {
		return ErrInvalidLevel
	}

	expected := u.GenerateLevelPassword(level)
	if subtle.ConstantTimeCompare([]byte(expected), []byte(password)) != 1 {
		return ErrInvalidLevelPassword
	}

	completedLevels, err := db.GetQueries().CompleteLevel(ctx, db.CompleteLevelParams{
		Mask: int64(1 << (level - 1)),
		ID:   u.ID,
	})
	if err != nil {
		return err
	}

	u.CompletedLevels = uint16(completedLevels)

	return nil
}

func ValidateUsername(username string) error {
	if len(username) < MinUsernameLength || len(username) > MaxUsernameLength {
		return ErrInvalidUsername
	}

	for i := 0; i < len(username); i++ {
		if username[i] < '!' || username[i] > '~' {
			return ErrInvalidUsername
		}
	}

	return nil
}
