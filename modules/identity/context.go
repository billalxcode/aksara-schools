package identity

import (
	"context"

	"app/modules/identity/models"
)

// membershipKey keeps the membership out of reach of other packages.
type membershipKey struct{}

// WithMembership returns a copy of ctx carrying membership.
func WithMembership(ctx context.Context, membership *models.SchoolMembership) context.Context {
	return context.WithValue(ctx, membershipKey{}, membership)
}

// MembershipFrom returns the membership attached to ctx, if any.
func MembershipFrom(ctx context.Context) (*models.SchoolMembership, bool) {
	membership, ok := ctx.Value(membershipKey{}).(*models.SchoolMembership)

	return membership, ok && membership != nil
}
