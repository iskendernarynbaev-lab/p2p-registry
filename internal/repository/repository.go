package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/iskendernarynbaev-lab/p2p-registry/internal/domain"
)

var ErrUserNotFound = errors.New("user not found")

type NodeRepository interface {
	Upsert(ctx context.Context, node domain.Node) error
	ListByUserID(ctx context.Context, userID string) ([]domain.Node, error)
}

type Repository struct {
	db *sql.DB
}

func NewNodeRepository(db *sql.DB) NodeRepository {
	return &Repository{db: db}
}

func (r *Repository) Upsert(ctx context.Context, node domain.Node) error {
	const query = `
INSERT INTO p2p_nodes (user_id, device_id, public_key)
VALUES ($1, $2, $3)
ON CONFLICT (user_id, device_id)
DO UPDATE SET
    public_key = EXCLUDED.public_key,
    updated_at = NOW();`

	if _, err := r.db.ExecContext(ctx, query, node.UserID, node.DeviceID, node.PublicKey); err != nil {
		return fmt.Errorf("upsert node: %w", err)
	}

	return nil
}

func (r *Repository) ListByUserID(ctx context.Context, userID string) ([]domain.Node, error) {
	const query = `
SELECT user_id, device_id, public_key, updated_at
FROM p2p_nodes
WHERE user_id = $1
ORDER BY device_id ASC;`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("query nodes by user_id: %w", err)
	}
	defer rows.Close()

	var nodes []domain.Node
	for rows.Next() {
		var node domain.Node
		if scanErr := rows.Scan(&node.UserID, &node.DeviceID, &node.PublicKey, &node.UpdatedAt); scanErr != nil {
			return nil, fmt.Errorf("scan node: %w", scanErr)
		}
		nodes = append(nodes, node)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate nodes rows: %w", err)
	}

	if len(nodes) == 0 {
		return nil, ErrUserNotFound
	}

	return nodes, nil
}
