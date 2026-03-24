package repository

import (
	"context"
	"errors"

	"p2pregistry/internal/domain"
)

var ErrUserNotFound = errors.New("user not found")

type NodeRepository interface {
	Upsert(ctx context.Context, node domain.Node) error
	ListByUserID(ctx context.Context, userID string) ([]domain.Node, error)
}
