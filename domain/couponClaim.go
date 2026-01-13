package domain

import (
	"context"
	"time"
)

// ------------------------------------------------------------------
// Contract
// ------------------------------------------------------------------
//
// This is the "Contract" or agreement for the domain model.
// It's called a contract because it only defines what needs to be done,
// without worrying about how to do it.
// Think of it as a blueprint, not the actual implementation.
//
// ------------------------------------------------------------------

type CouponClaimRepository interface {
	FindAllCtx(ctx context.Context, queryFilter *CouponClaimQueryFilter) (CouponClaimList, error)
	FindOneCtx(ctx context.Context, queryFilter *CouponClaimQueryFilter) (*CouponClaim, error)
	ClaimCtx(ctx context.Context, data *CouponClaim) error
}

type CouponClaimUseCase interface {
	ClaimCtx(ctx context.Context, input CouponClaimInputClaim) error
}

// ------------------------------------------------------------------
// Model
// ------------------------------------------------------------------
//
// This model is the representation of CouponClaim data.
//
// ------------------------------------------------------------------

type CouponClaim struct {
	ID         int       `json:"id" db:"id"`
	UserID     string    `json:"user_id" db:"user_id"`
	CouponName string    `json:"coupon_name" db:"coupon_name"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

func (c *CouponClaim) SetCreatedAtNow() {
	c.CreatedAt = time.Now().UTC()
}

func (c *CouponClaim) SetUpdatedAtNow() {
	c.UpdatedAt = time.Now().UTC()
}

func NewCouponClaim(userID string, couponName string) *CouponClaim {
	return &CouponClaim{
		UserID:     userID,
		CouponName: couponName,
	}
}

type CouponClaimList struct {
	Rows []*CouponClaim
}

func (c *CouponClaimList) Push(row *CouponClaim) {
	c.Rows = append(c.Rows, row)
}

func (c *CouponClaimList) First() *CouponClaim {
	if c.IsEmpty() {
		return nil
	}

	return c.Rows[0]
}

func (c *CouponClaimList) IsEmpty() bool {
	if len(c.Rows) < 1 {
		return true
	}

	return false
}

func (c *CouponClaimList) GetUserIDs() []string {
	result := make([]string, 0)

	if c.IsEmpty() {
		return result
	}

	for _, v := range c.Rows {
		if v == nil {
			continue
		}

		result = append(result, v.UserID)
	}

	return result
}

func NewCouponClaimList(rows ...*CouponClaim) CouponClaimList {
	var result CouponClaimList

	for _, row := range rows {
		if row == nil {
			continue
		}

		result.Push(row)
	}

	return result
}

// ------------------------------------------------------------------
// Filter
// ------------------------------------------------------------------
//
// This is a data structure for filtering or searching data.
//
// ------------------------------------------------------------------

type CouponClaimQueryFilter struct {
	UserID     string
	CouponName string
}

// ------------------------------------------------------------------
// Input
// ------------------------------------------------------------------
//
// Input is data that enters the system, usually from an HTTP request.
//
// ------------------------------------------------------------------

type CouponClaimInputClaim struct {
	UserID     string `json:"user_id"`
	CouponName string `json:"coupon_name"`
}
