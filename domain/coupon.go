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

type CouponRepository interface {
	FindOneCtx(ctx context.Context, queryFilter *CouponQueryFilter) (*Coupon, error)
	InsertCtx(ctx context.Context, data *Coupon) error
}

type CouponUseCase interface {
	GetDetailCtx(ctx context.Context, input CouponInputGetDetail) (*CouponDTO1, error)
	CreateCtx(ctx context.Context, input CouponInputCreate) error
}

// ------------------------------------------------------------------
// Model
// ------------------------------------------------------------------
//
// This model is the representation of Coupon data.
//
// ------------------------------------------------------------------

type Coupon struct {
	ID              int       `json:"id" db:"id"`
	Name            string    `json:"name" db:"name"`
	Amount          int       `json:"amount" db:"amount"`
	RemainingAmount int       `json:"remaining_amount" db:"remaining_amount"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

func (c *Coupon) SetCreatedAtNow() {
	c.CreatedAt = time.Now().UTC()
}

func (c *Coupon) SetUpdatedAtNow() {
	c.UpdatedAt = time.Now().UTC()
}

func NewCoupon(name string, amount int) *Coupon {
	return &Coupon{
		Name:            name,
		Amount:          amount,
		RemainingAmount: amount,
	}
}

// ------------------------------------------------------------------
// DTO (Data Transfer Object)
// ------------------------------------------------------------------
//
// A DTO is just for transferring data between layers or outside the system.
// It has no business logic at all; it's just a data "wrapper."
//
// ------------------------------------------------------------------

type CouponDTO1 struct {
	Name            string   `json:"name"`
	Amount          int      `json:"amount"`
	RemainingAmount int      `json:"remaining_amount"`
	ClaimedBy       []string `json:"claimed_by"`
}

func NewCouponDTO1(coupon *Coupon, couponClaimList CouponClaimList) *CouponDTO1 {
	if coupon == nil {
		return nil
	}

	return &CouponDTO1{
		Name:            coupon.Name,
		Amount:          coupon.Amount,
		RemainingAmount: coupon.RemainingAmount,
		ClaimedBy:       couponClaimList.GetUserIDs(),
	}
}

// ------------------------------------------------------------------
// Filter
// ------------------------------------------------------------------
//
// This is a data structure for filtering or searching data.
//
// ------------------------------------------------------------------

type CouponQueryFilter struct {
	Name string
}

// ------------------------------------------------------------------
// Input
// ------------------------------------------------------------------
//
// Input is data that enters the system, usually from an HTTP request.
//
// ------------------------------------------------------------------

type CouponInputGetDetail struct {
	Name string `params:"name"`
}

type CouponInputCreate struct {
	Name   string `json:"name"`
	Amount int    `json:"amount"`
}
