package storage

import (
	"context"
	"errors"
	"sync"

	"subscriptions-service/internal/domain/api"

	"github.com/google/uuid"
)

type MemorySubscriptionRepository struct {
	mu            sync.RWMutex
	subscriptions map[uuid.UUID]api.Subscription
}

func NewMemorySubscriptionRepository() *MemorySubscriptionRepository {
	return &MemorySubscriptionRepository{
		subscriptions: make(map[uuid.UUID]api.Subscription),
	}
}

func (r *MemorySubscriptionRepository) Create(ctx context.Context, subscription api.Subscription) (uuid.UUID, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if subscription.ID == uuid.Nil {
		subscription.ID = uuid.New()
	}

	r.subscriptions[subscription.ID] = subscription

	return subscription.ID, nil
}

func (r *MemorySubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (api.Subscription, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if subscription, ok := r.subscriptions[id]; ok {
		return subscription, nil
	}

	return api.Subscription{}, errors.New("subscription not found")

}

func (r *MemorySubscriptionRepository) Update(ctx context.Context, subscription api.Subscription) error {

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.subscriptions[subscription.ID]; !ok {
		return errors.New("subscription not found")
	}

	r.subscriptions[subscription.ID] = subscription

	return nil

}

func (r *MemorySubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.subscriptions[id]; !ok {
		return errors.New("subscription not found")
	}

	delete(r.subscriptions, id)

	return nil

}

func (r *MemorySubscriptionRepository) List(ctx context.Context, filter api.SubscriptionFilter) ([]api.Subscription, error) {

	r.mu.RLock()
	defer r.mu.RUnlock()

	var subscriptions []api.Subscription

	for _, subscription := range r.subscriptions {
		subscriptions = append(subscriptions, subscription)
	}

	return subscriptions, nil

}
