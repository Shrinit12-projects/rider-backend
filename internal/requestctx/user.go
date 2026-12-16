package requestctx

import (
	"context"

	"github.com/shrinit12-projects/rider-backend/internal/models"
)

type userContextKey struct{}
type identityStateKey struct{}

type IdentityState struct {
	UserID  string
	RiderID string
}

func WithIdentityState(ctx context.Context) (context.Context, *IdentityState) {
	state := &IdentityState{}
	return context.WithValue(ctx, identityStateKey{}, state), state
}

func WithUser(ctx context.Context, user *models.User) context.Context {
	if state, ok := ctx.Value(identityStateKey{}).(*IdentityState); ok {
		state.UserID = user.ID
		state.RiderID = user.RiderID
	}
	return context.WithValue(ctx, userContextKey{}, user)
}

func UserFromContext(ctx context.Context) (*models.User, bool) {
	user, ok := ctx.Value(userContextKey{}).(*models.User)
	return user, ok && user != nil
}
