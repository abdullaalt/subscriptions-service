package api

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	ID          uuid.UUID
	ServiceName string
	Price       int
	UserID      uuid.UUID
	StartDate   time.Time
	EndDate     *time.Time
}

type SubscriptionRepository interface {
	Create(ctx context.Context, subscription Subscription) (uuid.UUID, error)
	GetByID(ctx context.Context, id uuid.UUID) (Subscription, error)
	Update(ctx context.Context, subscription Subscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter SubscriptionFilter) ([]Subscription, error)
}

type SubscriptionService interface {
	TotalPrice(ctx context.Context, userID *uuid.UUID, serviceName *string, from, to time.Time) (int, error)
}

type SubscriptionFilter struct {
	UserID      *uuid.UUID
	ServiceName *string
	From        time.Time
	To          time.Time
}

type ErrorResponse struct {
	Message string `json:"message"`
}
