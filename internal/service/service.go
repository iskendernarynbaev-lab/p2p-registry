package service

import (
	"context"
	"errors"
	"strings"

	"github.com/iskendernarynbaev-lab/p2p-registry/internal/domain"
	"github.com/iskendernarynbaev-lab/p2p-registry/internal/repository"
)

var (
	ErrUserIDRequired         = errors.New("user_id is required")
	ErrUserIDMustStartWithAt  = errors.New("user_id must start with @")
	ErrUserIDMustContainColon = errors.New("user_id must contain :")
	ErrDeviceIDRequired       = errors.New("device_id is required")
	ErrDeviceIDTooLong        = errors.New("device_id must be at most 64 characters")
	ErrPublicKeyRequired      = errors.New("public_key is required")
	ErrPublicKeyTooShort      = errors.New("public_key must be at least 8 characters")
	ErrPublicKeyTooLong       = errors.New("public_key must be at most 256 characters")
)

type NodeService interface {
	UpsertNode(ctx context.Context, userID, deviceID, publicKey string) error
	GetNodesByUserID(ctx context.Context, userID string) ([]domain.Node, error)
}

type nodeService struct {
	repo repository.NodeRepository
}

func NewNodeService(repo repository.NodeRepository) NodeService {
	return &nodeService{repo: repo}
}

func (s *nodeService) UpsertNode(ctx context.Context, userID, deviceID, publicKey string) error {
	userID, deviceID, publicKey = normalizeInput(userID, deviceID, publicKey)
	if err := validate(userID, deviceID, publicKey); err != nil {
		return err
	}

	return s.repo.Upsert(ctx, domain.Node{
		UserID:    userID,
		DeviceID:  deviceID,
		PublicKey: publicKey,
	})
}

func (s *nodeService) GetNodesByUserID(ctx context.Context, userID string) ([]domain.Node, error) {
	return s.repo.ListByUserID(ctx, userID)
}

var _ NodeService = (*nodeService)(nil)

func validate(userID, deviceID, publicKey string) error {
	if userID == "" {
		return ErrUserIDRequired
	}
	if !strings.HasPrefix(userID, "@") {
		return ErrUserIDMustStartWithAt
	}
	if !strings.Contains(userID, ":") {
		return ErrUserIDMustContainColon
	}

	if deviceID == "" {
		return ErrDeviceIDRequired
	}
	if len(deviceID) > 64 {
		return ErrDeviceIDTooLong
	}

	if publicKey == "" {
		return ErrPublicKeyRequired
	}
	if len(publicKey) < 8 {
		return ErrPublicKeyTooShort
	}
	if len(publicKey) > 256 {
		return ErrPublicKeyTooLong
	}
	return nil
}

func normalizeInput(userID, deviceID, publicKey string) (string, string, string) {
	return strings.TrimSpace(userID), strings.TrimSpace(deviceID), strings.TrimSpace(publicKey)
}
