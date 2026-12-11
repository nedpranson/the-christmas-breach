package auth

import (
	"context"

	"github.com/nedpranson/the-christmas-breach/core/db"
	"github.com/nedpranson/the-christmas-breach/core/util"
)

func DeleteSession(ctx context.Context, token string) error {
	return db.GetQueries().DeleteSession(ctx, util.HashToken(token))
}

func CleanupSessions(ctx context.Context) error {
	return db.GetQueries().DeleteExpiredSessions(ctx)
}
