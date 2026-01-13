package couponClaim

import (
	"context"

	"github.com/dalikewara/test-flash-sale/domain"
)

type useCaseV1 struct {
	couponClaimRepo domain.CouponClaimRepository
}

func (u *useCaseV1) ClaimCtx(ctx context.Context, input domain.CouponClaimInputClaim) error {
	newCouponClaim := domain.NewCouponClaim(input.UserID, input.CouponName)

	if err := u.couponClaimRepo.ClaimCtx(ctx, newCouponClaim); err != nil {
		return err
	}

	return nil
}

func NewUseCaseV1(couponClaimRepo domain.CouponClaimRepository) domain.CouponClaimUseCase {
	return &useCaseV1{
		couponClaimRepo: couponClaimRepo,
	}
}
