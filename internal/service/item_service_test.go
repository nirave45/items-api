package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nischitha/items-api/internal/domain"
	"github.com/nischitha/items-api/internal/service"
	"github.com/nischitha/items-api/internal/service/mocks"
)

// helper — builds a sample item used across tests
func sampleItem() *domain.Item {
	return &domain.Item{
		ID:          "test-uuid-1234",
		Name:        "Test Item",
		Description: "A test item",
		Quantity:    10,
		Price:       9.99,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

// ── GetAll ────────────────────────────────────────────────────────────────────

func TestGetAll(t *testing.T) {
	tests := []struct {
		name        string
		repoReturn  []domain.Item
		repoErr     error
		wantLen     int
		wantErr     bool
	}{
		{
			name:       "returns all items successfully",
			repoReturn: []domain.Item{*sampleItem(), *sampleItem()},
			wantLen:    2,
			wantErr:    false,
		},
		{
			name:       "returns empty slice when no items",
			repoReturn: []domain.Item{},
			wantLen:    0,
			wantErr:    false,
		},
		{
			name:    "propagates repository error",
			repoErr: errors.New("db connection lost"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockRepo := &mocks.MockItemRepository{
				GetAllFn: func(ctx context.Context) ([]domain.Item, error) {
					return tt.repoReturn, tt.repoErr
				},
			}
			svc := service.NewItemService(mockRepo, nil) // nil = no Redis in unit tests

			// Act
			items, err := svc.GetAll(context.Background())

			// Assert
			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if len(items) != tt.wantLen {
				t.Errorf("expected %d items, got %d", tt.wantLen, len(items))
			}
		})
	}
}

// ── GetByID ───────────────────────────────────────────────────────────────────

func TestGetByID(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		repoReturn *domain.Item
		repoErr    error
		wantErr    bool
		wantErrIs  error
	}{
		{
			name:       "returns item when found",
			id:         "test-uuid-1234",
			repoReturn: sampleItem(),
			wantErr:    false,
		},
		{
			name:      "returns ErrNotFound when item missing",
			id:        "nonexistent",
			repoErr:   domain.ErrNotFound,
			wantErr:   true,
			wantErrIs: domain.ErrNotFound,
		},
		{
			name:    "propagates unexpected repository error",
			id:      "any-id",
			repoErr: errors.New("timeout"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mocks.MockItemRepository{
				GetByIDFn: func(ctx context.Context, id string) (*domain.Item, error) {
					return tt.repoReturn, tt.repoErr
				},
			}
			svc := service.NewItemService(mockRepo, nil)

			item, err := svc.GetByID(context.Background(), tt.id)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got nil")
					return
				}
				if tt.wantErrIs != nil && !errors.Is(err, tt.wantErrIs) {
					t.Errorf("expected error %v, got %v", tt.wantErrIs, err)
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if item == nil {
				t.Error("expected item but got nil")
			}
		})
	}
}

// ── Create ────────────────────────────────────────────────────────────────────

func TestCreate(t *testing.T) {
	validReq := domain.CreateItemRequest{
		Name:        "New Item",
		Description: "A brand new item",
		Quantity:    5,
		Price:       19.99,
	}

	tests := []struct {
		name       string
		req        domain.CreateItemRequest
		repoReturn *domain.Item
		repoErr    error
		wantErr    bool
	}{
		{
			name:       "creates item successfully",
			req:        validReq,
			repoReturn: sampleItem(),
			wantErr:    false,
		},
		{
			name:    "propagates repository error",
			req:     validReq,
			repoErr: errors.New("constraint violation"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			mockRepo := &mocks.MockItemRepository{
				CreateFn: func(ctx context.Context, req domain.CreateItemRequest) (*domain.Item, error) {
					called = true
					return tt.repoReturn, tt.repoErr
				},
				// GetAll invalidation call — not needed without Redis but mock must satisfy interface
			}
			svc := service.NewItemService(mockRepo, nil)

			item, err := svc.Create(context.Background(), tt.req)

			if !called {
				t.Error("expected repository.Create to be called")
			}
			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if item == nil {
				t.Error("expected item but got nil")
			}
		})
	}
}

// ── Delete ────────────────────────────────────────────────────────────────────

func TestDelete(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		repoErr error
		wantErr bool
	}{
		{
			name:    "deletes successfully",
			id:      "test-uuid-1234",
			wantErr: false,
		},
		{
			name:    "returns ErrNotFound when item missing",
			id:      "ghost-id",
			repoErr: domain.ErrNotFound,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &mocks.MockItemRepository{
				DeleteFn: func(ctx context.Context, id string) error {
					return tt.repoErr
				},
			}
			svc := service.NewItemService(mockRepo, nil)

			err := svc.Delete(context.Background(), tt.id)

			if tt.wantErr && err == nil {
				t.Error("expected error but got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}
