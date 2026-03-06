package service

import (
	"context"
	"time"

	"subscriptions-service/internal/model"
)

type Repository interface {
	Create(context.Context, *model.Subscription) error
	Get(context.Context, string) (*model.Subscription, error)
	Update(context.Context, *model.Subscription) error
	Delete(context.Context, string) error
	List(context.Context) ([]model.Subscription, error)
	CalculateTotal(context.Context, string, string, time.Time) (int, error)
}

type SubscriptionService struct {
	repo Repository
}

func NewSubscriptionService(r Repository) *SubscriptionService {
	return &SubscriptionService{repo: r}
}

func (s *SubscriptionService) Create(ctx context.Context, sub *model.Subscription) error {
	return s.repo.Create(ctx, sub)
}

func (s *SubscriptionService) Get(ctx context.Context, id string) (*model.Subscription, error) {
	return s.repo.Get(ctx, id)
}

func (s *SubscriptionService) Update(ctx context.Context, sub *model.Subscription) error {
	return s.repo.Update(ctx, sub)
}

func (s *SubscriptionService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *SubscriptionService) List(ctx context.Context) ([]model.Subscription, error) {
	return s.repo.List(ctx)
}

func (s *SubscriptionService) Total(
	ctx context.Context,
	userID, serviceName, fromStr string,
) (int, error) {

	from, _ := time.Parse("01-2006", fromStr)

	return s.repo.CalculateTotal(ctx, userID, serviceName, from)
}