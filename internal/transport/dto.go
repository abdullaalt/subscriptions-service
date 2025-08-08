package transport

import "github.com/google/uuid"

type Subscription struct {
	ServiceName string    `json:"service_name"`
	Price       int       `json:"price"`
	UserID      uuid.UUID `json:"user_id"`
	StartDate   string    `json:"start_date"`
	EndDate     *string   `json:"end_date,omitempty"`
}

type CreateSubscriptionRequest struct {
	Subscription
}

type UpdateSubscriptionRequest struct {
	Subscription
	ID uuid.UUID `json:"id"`
}
