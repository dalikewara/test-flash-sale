package coupon

import (
	"context"
	"fmt"
	"strings"

	"github.com/dalikewara/test-flash-sale/common"
	"github.com/dalikewara/test-flash-sale/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type repositoryPGXPool struct {
	db *pgxpool.Pool
}

func (r *repositoryPGXPool) FindOneCtx(ctx context.Context, queryFilter *domain.CouponQueryFilter) (*domain.Coupon, error) {
	query := `
		SELECT
			id,
			name,
			amount,
			remaining_amount,
			created_at,
			updated_at
		FROM coupons
		WHERE %s
	`

	var args []interface{}
	var whereClauses []string

	argsCounter := 1

	if !common.IsEmptyString(queryFilter.Name) {
		whereClauses = append(whereClauses, fmt.Sprintf("name = $%v", argsCounter))
		args = append(args, queryFilter.Name)
		argsCounter++
	}

	if len(whereClauses) < 1 {
		return nil, nil
	}

	query = fmt.Sprintf(query, strings.Join(whereClauses, " AND "))

	var result domain.Coupon

	if err := r.db.QueryRow(ctx, query, args...).Scan(
		&result.ID,
		&result.Name,
		&result.Amount,
		&result.RemainingAmount,
		&result.CreatedAt,
		&result.UpdatedAt,
	); err != nil {
		if common.PGXPoolIsNoRows(err) {
			return nil, nil
		}

		return &result, common.ErrDBGeneral.AddDebug(err).Log()
	}

	return &result, nil
}

func (r *repositoryPGXPool) InsertCtx(ctx context.Context, data *domain.Coupon) error {
	if data == nil {
		return common.ErrNoDataToBeInserted.Log()
	}

	if data.RemainingAmount < data.Amount {
		data.RemainingAmount = data.Amount
	}

	data.SetCreatedAtNow()
	data.SetUpdatedAtNow()

	query := `
		INSERT INTO
			coupons
			(name,
			amount,
			remaining_amount,
			created_at,
			updated_at)
		VALUES
			($1, $2, $3, $4, $5)
		RETURNING id
	`
	args := []interface{}{
		data.Name,
		data.Amount,
		data.RemainingAmount,
		data.CreatedAt,
		data.UpdatedAt,
	}

	var id int

	if err := r.db.QueryRow(ctx, query, args...).Scan(&id); err != nil {
		if common.PGXPoolIsDuplicateKey(err) {
			return common.ErrCouponAlreadyExists.AddDebug(err).Log()
		}

		return common.ErrDBGeneral.AddDebug(err).Log()
	}

	data.ID = id

	return nil
}

func NewRepositoryPGXPool(db *pgxpool.Pool) domain.CouponRepository {
	return &repositoryPGXPool{
		db: db,
	}
}
