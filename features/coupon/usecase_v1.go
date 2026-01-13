package coupon

import (
	"context"

	"github.com/dalikewara/test-flash-sale/common"
	"github.com/dalikewara/test-flash-sale/domain"
)

type useCaseV1 struct {
	couponRepo      domain.CouponRepository
	couponClaimRepo domain.CouponClaimRepository
}

func (u *useCaseV1) GetDetailCtx(ctx context.Context, input domain.CouponInputGetDetail) (*domain.CouponDTO1, error) {
	coupon, err := u.couponRepo.FindOneCtx(ctx, &domain.CouponQueryFilter{
		Name: input.Name,
	})
	if err != nil {
		return nil, err
	}
	if coupon == nil {
		return nil, common.ErrCouponNotFound.Log()
	}

	couponClaimList, err := u.couponClaimRepo.FindAllCtx(ctx, &domain.CouponClaimQueryFilter{
		CouponName: coupon.Name,
	})
	if err != nil {
		return nil, err
	}

	return domain.NewCouponDTO1(coupon, couponClaimList), nil
}

func (u *useCaseV1) CreateCtx(ctx context.Context, input domain.CouponInputCreate) error {
	newCoupon := domain.NewCoupon(input.Name, input.Amount)

	if err := u.couponRepo.InsertCtx(ctx, newCoupon); err != nil {
		return err
	}

	return nil
}

func NewUseCaseV1(couponRepo domain.CouponRepository, couponClaimRepo domain.CouponClaimRepository) domain.CouponUseCase {
	return &useCaseV1{
		couponRepo:      couponRepo,
		couponClaimRepo: couponClaimRepo,
	}
}
