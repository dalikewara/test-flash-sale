package couponClaim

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

func (r *repositoryPGXPool) FindAllCtx(ctx context.Context, queryFilter *domain.CouponClaimQueryFilter) (domain.CouponClaimList, error) {
	var result domain.CouponClaimList

	query := `
		SELECT
			id,
			user_id,
			coupon_name,
			created_at,
			updated_at
		FROM coupon_claims
		WHERE %s
	`

	var args []interface{}
	var whereClauses []string

	argsCounter := 1

	if !common.IsEmptyString(queryFilter.UserID) {
		whereClauses = append(whereClauses, fmt.Sprintf("user_id = $%v", argsCounter))
		args = append(args, queryFilter.UserID)
		argsCounter++
	}

	if !common.IsEmptyString(queryFilter.CouponName) {
		whereClauses = append(whereClauses, fmt.Sprintf("coupon_name = $%v", argsCounter))
		args = append(args, queryFilter.CouponName)
		argsCounter++
	}

	if len(whereClauses) < 1 {
		return result, nil
	}

	query = fmt.Sprintf(query, strings.Join(whereClauses, " AND "))

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		if common.PGXPoolIsNoRows(err) {
			return result, nil
		}

		return result, common.ErrDBGeneral.AddDebug(err).Log()
	}

	for rows.Next() {
		var row domain.CouponClaim

		if err = rows.Scan(
			&row.ID,
			&row.UserID,
			&row.CouponName,
			&row.CreatedAt,
			&row.UpdatedAt,
		); err != nil {
			return result, common.ErrDBGeneral.AddDebug(err).Log()
		}

		result.Push(&row)
	}

	return result, nil
}

func (r *repositoryPGXPool) FindOneCtx(ctx context.Context, queryFilter *domain.CouponClaimQueryFilter) (*domain.CouponClaim, error) {
	rows, err := r.FindAllCtx(ctx, queryFilter)
	if err != nil {
		return nil, err
	}

	return rows.First(), nil
}

func (r *repositoryPGXPool) ClaimCtx(ctx context.Context, data *domain.CouponClaim) error {
	if data == nil {
		return common.ErrNoDataToBeClaimed.Log()
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return common.ErrDBGeneral.AddDebug(err).Log()
	}

	defer tx.Rollback(ctx)

	query := `
		SELECT
			remaining_amount
		FROM coupons
		WHERE name = $1
		FOR UPDATE
	`
	args := []interface{}{
		data.CouponName,
	}

	var remainingAmount int

	if err := tx.QueryRow(ctx, query, args...).Scan(&remainingAmount); err != nil {
		if common.PGXPoolIsNoRows(err) {
			return common.ErrCouponNotFound.AddDebug(err).Log()
		}

		return common.ErrDBGeneral.AddDebug(err).Log()
	}

	if remainingAmount < 1 {
		return common.ErrCouponQuotaExceeded.AddDebug(err).Log()
	}

	data.SetCreatedAtNow()
	data.SetUpdatedAtNow()

	query = `
		INSERT INTO
			coupon_claims
			(user_id,
			coupon_name,
			created_at,
			updated_at)
		VALUES
			($1, $2, $3, $4)
		RETURNING id
	`
	args = []interface{}{
		data.UserID,
		data.CouponName,
		data.CreatedAt,
		data.UpdatedAt,
	}

	var id int

	if err := tx.QueryRow(ctx, query, args...).Scan(&id); err != nil {
		if common.PGXPoolIsDuplicateKey(err) {
			return common.ErrCouponAlreadyClaimed.AddDebug(err).Log()
		}

		return common.ErrDBGeneral.AddDebug(err).Log()
	}

	data.ID = id

	query = `
		UPDATE coupons
		SET remaining_amount = remaining_amount - 1, updated_at = $1
		WHERE name = $2 AND remaining_amount > 0
	`
	args = []interface{}{
		data.UpdatedAt,
		data.CouponName,
	}

	if _, err := tx.Exec(ctx, query, args...); err != nil {
		return common.ErrDBGeneral.AddDebug(err).Log()
	}

	if err := tx.Commit(ctx); err != nil {
		return common.ErrDBGeneral.AddDebug(err).Log()
	}

	return nil
}

func NewRepositoryPGXPool(db *pgxpool.Pool) domain.CouponClaimRepository {
	return &repositoryPGXPool{
		db: db,
	}
}
