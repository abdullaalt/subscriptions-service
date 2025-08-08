package service

import (
	"context"
	"errors"
	"fmt"
	"subscriptions-service/internal/domain/api"
	"time"

	"github.com/google/uuid"
)

type SubscriptionService struct {
	repo api.SubscriptionRepository
}

func NewSubscriptionService(repo api.SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{repo: repo}
}

func (s *SubscriptionService) TotalPrice(ctx context.Context, userID *uuid.UUID, serviceName *string, from, to time.Time) (int, error) {

	filter := api.SubscriptionFilter{}

	if userID != nil && *userID != uuid.Nil {
		p, err := uuid.Parse(userID.String())
		if err != nil {
			return 0, err
		}
		filter.UserID = &p
	}

	if serviceName != nil && *serviceName != "" {
		filter.ServiceName = serviceName
	}

	if !from.IsZero() {
		filter.From = from
	}

	if !to.IsZero() {
		filter.To = to
	}

	subs, err := s.repo.List(ctx, filter)
	fmt.Println(subs)
	if err != nil {
		return 0, err
	}

	total := 0

	for _, subs := range subs {

		total += subs.Price

	}

	return total, nil

}

func (s *SubscriptionService) CreateSubscription(ctx context.Context, subscription api.Subscription) (uuid.UUID, error) {

	if subscription.Price < 0 {
		return uuid.Nil, errors.New("price cannot be negative")
	}

	if subscription.ServiceName == "" {
		return uuid.Nil, errors.New("service name cannot be empty")
	}

	if subscription.StartDate.IsZero() || subscription.StartDate.After(time.Now()) {
		return uuid.Nil, errors.New("start date cannot be empty or in the future")
	}

	return s.repo.Create(ctx, subscription)
}

func (s *SubscriptionService) GetSubscriptionByID(ctx context.Context, id uuid.UUID) (api.Subscription, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *SubscriptionService) UpdateSubscription(ctx context.Context, subscription api.Subscription) error {
	return s.repo.Update(ctx, subscription)
}

func (s *SubscriptionService) DeleteSubscription(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *SubscriptionService) ListSubscriptions(ctx context.Context) ([]api.Subscription, error) {
	return s.repo.List(ctx, api.SubscriptionFilter{})
}
