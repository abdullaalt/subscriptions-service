package pg

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"subscriptions-service/internal/domain/api"
)

type PostgresSubscriptionRepository struct {
	DB            *gorm.DB
	mu            sync.RWMutex
	subscriptions map[uuid.UUID]api.Subscription
}

func NewPostgresSubscriptionRepository(db *gorm.DB) *PostgresSubscriptionRepository {
	return &PostgresSubscriptionRepository{
		subscriptions: make(map[uuid.UUID]api.Subscription),
		DB:            db,
	}
}

func (r *PostgresSubscriptionRepository) Create(ctx context.Context, subscription api.Subscription) (uuid.UUID, error) {

	r.mu.Lock()
	defer r.mu.Unlock()

	if subscription.ID == uuid.Nil {
		subscription.ID = uuid.New()
	}

	err := r.DB.Create(&subscription).Error
	if err != nil {
		return uuid.Nil, err
	}

	return subscription.ID, nil

}

func (r *PostgresSubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (api.Subscription, error) {

	r.mu.Lock()
	defer r.mu.Unlock()

	subscription := api.Subscription{}

	err := r.DB.First(&subscription, id).Error
	if err != nil {
		return api.Subscription{}, err
	}

	return subscription, nil

}

func (r *PostgresSubscriptionRepository) Update(ctx context.Context, subscription api.Subscription) error {

	r.mu.Lock()
	defer r.mu.Unlock()

	old_subs := api.Subscription{}
	err := r.DB.First(&old_subs, subscription.ID).Error
	if err != nil {
		return err
	}

	err = r.DB.Save(&subscription).Error
	if err != nil {
		return err
	}

	return nil

}

func (r *PostgresSubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {

	r.mu.Lock()
	defer r.mu.Unlock()

	subscription := api.Subscription{}
	err := r.DB.First(&subscription, id).Error
	if err != nil {
		return err
	}

	err = r.DB.Delete(&api.Subscription{}, id).Error
	if err != nil {
		return err
	}

	return nil

}

func (r *PostgresSubscriptionRepository) List(ctx context.Context, filter api.SubscriptionFilter) ([]api.Subscription, error) {

	r.mu.Lock()
	defer r.mu.Unlock()
	fmt.Println(filter)
	var subscriptions []api.Subscription
	query := r.DB.WithContext(ctx)

	if filter.UserID != nil {
		fmt.Println("user_id", filter.UserID)
		query = query.Where("user_id = ?", filter.UserID)
	}

	if filter.ServiceName != nil {
		fmt.Println("service_name", filter.ServiceName)
		query = query.Where("service_name = ?", filter.ServiceName)
	}

	if !filter.From.IsZero() {
		fmt.Println("from", filter.From)
		query = query.Where("created_at >= ?", filter.From)
	}

	if !filter.To.IsZero() {
		fmt.Println("to", filter.To)
		query = query.Where("created_at <= ?", filter.To)
	}

	err := query.Find(&subscriptions).Error
	if err != nil {
		return nil, err
	}

	return subscriptions, nil

}

func (r *PostgresSubscriptionRepository) TotalPrice(ctx context.Context) (float64, error) {

	r.mu.Lock()
	defer r.mu.Unlock()

	var price float64
	err := r.DB.Raw("SELECT sum(price) FROM subscriptions").Scan(&price).Error
	if err != nil {
		return 0, err
	}

	return price, nil

}
