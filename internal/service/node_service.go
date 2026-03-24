package service

import (
	"context"
	"errors"
	"regexp"

	"p2pregistry/internal/domain"
	"p2pregistry/internal/repository"
)

var (
	userIDPattern    = regexp.MustCompile(`^@[A-Za-z0-9._=\-/]+:[A-Za-z0-9.\-]+$`)
	deviceIDPattern  = regexp.MustCompile(`^[A-Za-z0-9]{1,64}$`)
	publicKeyPattern = regexp.MustCompile(`^[A-Fa-f0-9]{8,1000}$`)

	ErrInvalidUserID    = errors.New("invalid user_id")
	ErrInvalidDeviceID  = errors.New("invalid device_id")
	ErrInvalidPublicKey = errors.New("invalid public_key")
)

type NodeService struct {
	repo repository.NodeRepository
}

func NewNodeService(repo repository.NodeRepository) *NodeService {
	return &NodeService{repo: repo}
}

func (s *NodeService) UpsertNode(ctx context.Context, userID, deviceID, publicKey string) error {
	if err := validate(userID, deviceID, publicKey); err != nil {
		return err
	}

	return s.repo.Upsert(ctx, domain.Node{
		UserID:    userID,
		DeviceID:  deviceID,
		PublicKey: publicKey,
	})
}

func (s *NodeService) GetNodesByUserID(ctx context.Context, userID string) ([]domain.Node, error) {
	return s.repo.ListByUserID(ctx, userID)
}

func validate(userID, deviceID, publicKey string) error {
	if !userIDPattern.MatchString(userID) {
		return ErrInvalidUserID
	}
	if !deviceIDPattern.MatchString(deviceID) {
		return ErrInvalidDeviceID
	}
	if !publicKeyPattern.MatchString(publicKey) {
		return ErrInvalidPublicKey
	}
	return nil
}
