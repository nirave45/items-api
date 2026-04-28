package mocks

import (
	"context"

	"github.com/nischitha/items-api/internal/domain"
)

// MockItemRepository is a hand-rolled mock of repository.ItemRepository.
// No third-party mock library needed — keeps the test setup simple.
type MockItemRepository struct {
	// Injected behaviour — each test sets only what it needs
	GetAllFn   func(ctx context.Context) ([]domain.Item, error)
	GetByIDFn  func(ctx context.Context, id string) (*domain.Item, error)
	CreateFn   func(ctx context.Context, req domain.CreateItemRequest) (*domain.Item, error)
	UpdateFn   func(ctx context.Context, id string, req domain.UpdateItemRequest) (*domain.Item, error)
	DeleteFn   func(ctx context.Context, id string) error
}

func (m *MockItemRepository) GetAll(ctx context.Context) ([]domain.Item, error) {
	return m.GetAllFn(ctx)
}
func (m *MockItemRepository) GetByID(ctx context.Context, id string) (*domain.Item, error) {
	return m.GetByIDFn(ctx, id)
}
func (m *MockItemRepository) Create(ctx context.Context, req domain.CreateItemRequest) (*domain.Item, error) {
	return m.CreateFn(ctx, req)
}
func (m *MockItemRepository) Update(ctx context.Context, id string, req domain.UpdateItemRequest) (*domain.Item, error) {
	return m.UpdateFn(ctx, id, req)
}
func (m *MockItemRepository) Delete(ctx context.Context, id string) error {
	return m.DeleteFn(ctx, id)
}
