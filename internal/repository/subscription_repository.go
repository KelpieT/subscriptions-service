package repository

import (
	"context"
	"time"

	"subscriptions-service/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SubscriptionRepository struct {
	db *pgxpool.Pool
}

func NewSubscriptionRepository(db *pgxpool.Pool) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func (r *SubscriptionRepository) Create(ctx context.Context, s *model.Subscription) error {
	query := `
	INSERT INTO subscriptions (id, user_id, service_name, price, start_date)
	VALUES ($1,$2,$3,$4,$5)`

	_, err := r.db.Exec(ctx, query,
		s.ID, s.UserID, s.ServiceName, s.Price, s.StartDate)

	return err
}

func (r *SubscriptionRepository) Get(ctx context.Context, id string) (*model.Subscription, error) {
	query := `
	SELECT id, user_id, service_name, price, start_date
	FROM subscriptions
	WHERE id=$1`

	var s model.Subscription
	err := r.db.QueryRow(ctx, query, id).Scan(
		&s.ID,
		&s.UserID,
		&s.ServiceName,
		&s.Price,
		&s.StartDate,
	)

	if err != nil {
		return nil, err
	}

	return &s, nil
}

func (r *SubscriptionRepository) Update(ctx context.Context, s *model.Subscription) error {
	query := `
	UPDATE subscriptions
	SET id=$1,
	    user_id=$2,
	    service_name=$3,
	    price=$4,
	    start_date=$5
	WHERE id=$1`

	_, err := r.db.Exec(ctx, query,
		s.ID,
		s.UserID,
		s.ServiceName,
		s.Price,
		s.StartDate,
	)

	return err
}

func (r *SubscriptionRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM subscriptions WHERE id=$1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *SubscriptionRepository) List(ctx context.Context) ([]model.Subscription, error) {
	query := `
	SELECT id, user_id, service_name, price, start_date
	FROM subscriptions
	ORDER BY start_date DESC`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []model.Subscription

	for rows.Next() {
		var s model.Subscription
		err := rows.Scan(
			&s.ID,
			&s.UserID,
			&s.ServiceName,
			&s.Price,
			&s.StartDate,
		)
		if err != nil {
			return nil, err
		}
		subs = append(subs, s)
	}

	return subs, nil
}

func (r *SubscriptionRepository) CalculateTotal(
	ctx context.Context,
	userID, serviceName string,
	from time.Time,
) (int, error) {

	query := `
	SELECT COALESCE(SUM(price),0)
	FROM subscriptions
	WHERE user_id=$1
	AND service_name=$2
	AND start_date >= $3`

	var total int
	err := r.db.QueryRow(ctx, query, userID, serviceName, from).Scan(&total)
	return total, err
}


