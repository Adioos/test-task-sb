package repository

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/Adioos/test-task-sb/internal/models"
)


var ErrNotFound = errors.New("subscription not found")

// ListFilter narrows down the List query.
type ListFilter struct {
	UserID *uuid.UUID
	Limit  int
	Offset int
}

// TotalFilter narrows down the Total query.
type TotalFilter struct {
	UserID      *uuid.UUID
	ServiceName *string
	From        models.MonthYear
	To          models.MonthYear
}

type SubscriptionRepository interface {
	Create(ctx context.Context, s *models.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Subscription, error)
	Update(ctx context.Context, s *models.Subscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter ListFilter) ([]models.Subscription, error)
	Total(ctx context.Context, filter TotalFilter) (int, error)
}

type SubscriptionPostgresRepository struct {
	db *sql.DB
}

func NewSubscriptionPostgresRepository(db *sql.DB) *SubscriptionPostgresRepository {
	return &SubscriptionPostgresRepository{db: db}
}

func (r *SubscriptionPostgresRepository) Create(ctx context.Context, s *models.Subscription) error {
	const query = `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`

	return r.db.QueryRowContext(ctx, query, s.ServiceName, s.Price, s.UserID, s.StartDate, s.EndDate).
		Scan(&s.ID)
}

func (r *SubscriptionPostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Subscription, error) {
	const query = `
		SELECT id, service_name, price, user_id, start_date, end_date
		FROM subscriptions
		WHERE id = $1`

	var s models.Subscription
	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &s.EndDate)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SubscriptionPostgresRepository) Update(ctx context.Context, s *models.Subscription) error {
	const query = `
		UPDATE subscriptions
		SET service_name = $1, price = $2, user_id = $3, start_date = $4, end_date = $5
		WHERE id = $6`

	res, err := r.db.ExecContext(ctx, query, s.ServiceName, s.Price, s.UserID, s.StartDate, s.EndDate, s.ID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SubscriptionPostgresRepository) Delete(ctx context.Context, id uuid.UUID) error {
	const query = `DELETE FROM subscriptions WHERE id = $1`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SubscriptionPostgresRepository) List(ctx context.Context, filter ListFilter) ([]models.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date
		FROM subscriptions`

	args := []any{}
	if filter.UserID != nil {
		args = append(args, *filter.UserID)
		query += " WHERE user_id = $" + strconv.Itoa(len(args))
	}

	query += " ORDER BY start_date DESC"

	if filter.Limit > 0 {
		args = append(args, filter.Limit)
		query += " LIMIT $" + strconv.Itoa(len(args))
	}
	if filter.Offset > 0 {
		args = append(args, filter.Offset)
		query += " OFFSET $" + strconv.Itoa(len(args))
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subs := make([]models.Subscription, 0)
	for rows.Next() {
		var s models.Subscription
		if err := rows.Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &s.EndDate); err != nil {
			return nil, err
		}
		subs = append(subs, s)
	}
	return subs, rows.Err()
}

// Total считает суммарную стоимость подписок, попадающих в период [from, to],
// с опциональной фильтрацией по пользователю и названию сервиса.
// Пересечение периода каждой подписки с [from, to] вычисляется прямо в БД.
func (r *SubscriptionPostgresRepository) Total(ctx context.Context, filter TotalFilter) (int, error) {
	from := time.Time(filter.From)
	to := time.Time(filter.To)
	args := []any{from, to}

	where := `start_date <= $2 AND (end_date IS NULL OR end_date >= $1)`
	if filter.UserID != nil {
		args = append(args, *filter.UserID)
		where += " AND user_id = $" + strconv.Itoa(len(args))
	}
	if filter.ServiceName != nil {
		args = append(args, *filter.ServiceName)
		where += " AND service_name = $" + strconv.Itoa(len(args))
	}

	query := `
		SELECT COALESCE(SUM(price * (
			(EXTRACT(YEAR  FROM period_end) - EXTRACT(YEAR  FROM period_start)) * 12 +
			 EXTRACT(MONTH FROM period_end) - EXTRACT(MONTH FROM period_start) + 1
		))::int, 0)
		FROM (
			SELECT
				price,
				GREATEST(start_date, $1)                  AS period_start,
				LEAST(COALESCE(end_date, $2::date), $2::date) AS period_end
			FROM subscriptions
			WHERE ` + where + `
		) sub`

	var total int
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&total)
	return total, err
}
