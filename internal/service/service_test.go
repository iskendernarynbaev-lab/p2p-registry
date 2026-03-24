package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/iskendernarynbaev-lab/p2p-registry/internal/domain"
	"github.com/iskendernarynbaev-lab/p2p-registry/internal/repository"
)

func TestUpsertNodeValidation(t *testing.T) {
	tests := []struct {
		name      string
		userID    string
		deviceID  string
		publicKey string
		wantErr   error
	}{
		{name: "empty user_id", userID: "", deviceID: "dev1", publicKey: "12345678", wantErr: ErrUserIDRequired},
		{name: "user_id without at", userID: "alice:example.com", deviceID: "dev1", publicKey: "12345678", wantErr: ErrUserIDMustStartWithAt},
		{name: "user_id without colon", userID: "@aliceexample.com", deviceID: "dev1", publicKey: "12345678", wantErr: ErrUserIDMustContainColon},
		{name: "empty device_id", userID: "@alice:example.com", deviceID: "", publicKey: "12345678", wantErr: ErrDeviceIDRequired},
		{name: "too long device_id", userID: "@alice:example.com", deviceID: repeat("a", 65), publicKey: "12345678", wantErr: ErrDeviceIDTooLong},
		{name: "empty public_key", userID: "@alice:example.com", deviceID: "dev1", publicKey: "", wantErr: ErrPublicKeyRequired},
		{name: "short public_key", userID: "@alice:example.com", deviceID: "dev1", publicKey: "1234567", wantErr: ErrPublicKeyTooShort},
		{name: "long public_key", userID: "@alice:example.com", deviceID: "dev1", publicKey: repeat("f", 257), wantErr: ErrPublicKeyTooLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewNodeService(&repoStub{})
			err := svc.UpsertNode(context.Background(), tt.userID, tt.deviceID, tt.publicKey)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestUpsertNodeTrimsAndCallsRepository(t *testing.T) {
	stub := &repoStub{}
	svc := NewNodeService(stub)

	err := svc.UpsertNode(context.Background(), "  @alice:example.com  ", "  dev1  ", "  12345678  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !stub.upsertCalled {
		t.Fatal("expected repository Upsert to be called")
	}
	if stub.lastNode.UserID != "@alice:example.com" {
		t.Fatalf("unexpected user_id: %q", stub.lastNode.UserID)
	}
	if stub.lastNode.DeviceID != "dev1" {
		t.Fatalf("unexpected device_id: %q", stub.lastNode.DeviceID)
	}
	if stub.lastNode.PublicKey != "12345678" {
		t.Fatalf("unexpected public_key: %q", stub.lastNode.PublicKey)
	}
}

func TestGetNodesByUserIDPassThrough(t *testing.T) {
	expected := []domain.Node{
		{UserID: "@alice:example.com", DeviceID: "A", PublicKey: "12345678", UpdatedAt: time.Now()},
	}
	stub := &repoStub{listResult: expected}
	svc := NewNodeService(stub)

	got, err := svc.GetNodesByUserID(context.Background(), "@alice:example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0].DeviceID != "A" {
		t.Fatalf("unexpected result: %+v", got)
	}
	if !stub.listCalled {
		t.Fatal("expected repository ListByUserID to be called")
	}
}

func TestGetNodesByUserIDErrorPassThrough(t *testing.T) {
	stub := &repoStub{listErr: repository.ErrUserNotFound}
	svc := NewNodeService(stub)

	_, err := svc.GetNodesByUserID(context.Background(), "@alice:example.com")
	if !errors.Is(err, repository.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

type repoStub struct {
	upsertCalled bool
	lastNode     domain.Node
	upsertErr    error

	listCalled bool
	listResult []domain.Node
	listErr    error
}

func (r *repoStub) Upsert(_ context.Context, node domain.Node) error {
	r.upsertCalled = true
	r.lastNode = node
	return r.upsertErr
}

func (r *repoStub) ListByUserID(_ context.Context, _ string) ([]domain.Node, error) {
	r.listCalled = true
	return r.listResult, r.listErr
}

func repeat(s string, count int) string {
	out := ""
	for i := 0; i < count; i++ {
		out += s
	}
	return out
}
