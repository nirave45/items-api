package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/nischitha/items-api/internal/domain"
	"github.com/nischitha/items-api/internal/repository"
	"github.com/redis/go-redis/v9"
)

const (
	cachePrefix = "item:"
	cacheTTL    = 5 * time.Minute
	allItemsKey = "items:all"
)

// ItemService defines the business logic contract.
type ItemService interface {
	GetAll(ctx context.Context) ([]domain.Item, error)
	GetByID(ctx context.Context, id string) (*domain.Item, error)
	Create(ctx context.Context, req domain.CreateItemRequest) (*domain.Item, error)
	Update(ctx context.Context, id string, req domain.UpdateItemRequest) (*domain.Item, error)
	Delete(ctx context.Context, id string) error
}

// itemService is the concrete implementation.
// It wraps the repository with Redis caching.
type itemService struct {
	repo  repository.ItemRepository
	cache *redis.Client
}

// NewItemService returns a new ItemService.
// cache may be nil — the service degrades gracefully without Redis.
func NewItemService(repo repository.ItemRepository, cache *redis.Client) ItemService {
	return &itemService{repo: repo, cache: cache}
}

func (s *itemService) GetAll(ctx context.Context) ([]domain.Item, error) {
	// Try cache first
	if s.cache != nil {
		cached, err := s.cache.Get(ctx, allItemsKey).Result()
		if err == nil {
			var items []domain.Item
			if err := json.Unmarshal([]byte(cached), &items); err == nil {
				log.Println("[cache] HIT items:all")
				return items, nil
			}
		}
	}

	items, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	// Populate cache
	if s.cache != nil {
		if data, err := json.Marshal(items); err == nil {
			s.cache.Set(ctx, allItemsKey, data, cacheTTL)
			log.Println("[cache] SET items:all")
		}
	}
	return items, nil
}

func (s *itemService) GetByID(ctx context.Context, id string) (*domain.Item, error) {
	key := fmt.Sprintf("%s%s", cachePrefix, id)

	// Try cache first
	if s.cache != nil {
		cached, err := s.cache.Get(ctx, key).Result()
		if err == nil {
			var item domain.Item
			if err := json.Unmarshal([]byte(cached), &item); err == nil {
				log.Printf("[cache] HIT %s\n", key)
				return &item, nil
			}
		}
	}

	item, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Populate cache
	if s.cache != nil {
		if data, err := json.Marshal(item); err == nil {
			s.cache.Set(ctx, key, data, cacheTTL)
			log.Printf("[cache] SET %s\n", key)
		}
	}
	return item, nil
}

func (s *itemService) Create(ctx context.Context, req domain.CreateItemRequest) (*domain.Item, error) {
	item, err := s.repo.Create(ctx, req)
	if err != nil {
		return nil, err
	}
	// Invalidate the all-items cache so next GET /items is fresh
	s.invalidate(ctx, allItemsKey)
	return item, nil
}

func (s *itemService) Update(ctx context.Context, id string, req domain.UpdateItemRequest) (*domain.Item, error) {
	item, err := s.repo.Update(ctx, id, req)
	if err != nil {
		return nil, err
	}
	// Invalidate both the specific item cache and the list cache
	s.invalidate(ctx, fmt.Sprintf("%s%s", cachePrefix, id))
	s.invalidate(ctx, allItemsKey)
	return item, nil
}

func (s *itemService) Delete(ctx context.Context, id string) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		return err
	}
	s.invalidate(ctx, fmt.Sprintf("%s%s", cachePrefix, id))
	s.invalidate(ctx, allItemsKey)
	return nil
}

// invalidate removes a key from Redis, logging but not failing on errors.
func (s *itemService) invalidate(ctx context.Context, key string) {
	if s.cache == nil {
		return
	}
	if err := s.cache.Del(ctx, key).Err(); err != nil && !errors.Is(err, redis.Nil) {
		log.Printf("[cache] WARN could not invalidate %s: %v\n", key, err)
	} else {
		log.Printf("[cache] DEL %s\n", key)
	}
}
