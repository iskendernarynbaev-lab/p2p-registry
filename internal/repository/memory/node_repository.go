package memory

import (
	"context"
	"sort"
	"sync"
	"time"

	"p2pregistry/internal/domain"
	"p2pregistry/internal/repository"
)

type NodeRepository struct {
	mu    sync.RWMutex
	nodes map[string]map[string]domain.Node
}

func NewNodeRepository() *NodeRepository {
	return &NodeRepository{
		nodes: make(map[string]map[string]domain.Node),
	}
}

func (r *NodeRepository) Upsert(_ context.Context, node domain.Node) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.nodes[node.UserID] == nil {
		r.nodes[node.UserID] = make(map[string]domain.Node)
	}

	node.UpdatedAt = time.Now().UTC()
	r.nodes[node.UserID][node.DeviceID] = node
	return nil
}

func (r *NodeRepository) ListByUserID(_ context.Context, userID string) ([]domain.Node, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	userNodes := r.nodes[userID]
	if len(userNodes) == 0 {
		return nil, repository.ErrUserNotFound
	}

	nodes := make([]domain.Node, 0, len(userNodes))
	for _, node := range userNodes {
		nodes = append(nodes, node)
	}

	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].DeviceID < nodes[j].DeviceID
	})

	return nodes, nil
}
