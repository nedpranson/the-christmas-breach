package levels

import (
	"context"

	"github.com/nedpranson/the-christmas-breach/core/assert"
)

type levelKey struct{}

func WithLevel(ctx context.Context, id int) context.Context {
	return context.WithValue(ctx, levelKey{}, id)
}

func LevelFromContext(ctx context.Context) int {
	id, ok := ctx.Value(levelKey{}).(int)
	assert.True(ok && id > 0, "level id is missing from the request context")
	return id
}
