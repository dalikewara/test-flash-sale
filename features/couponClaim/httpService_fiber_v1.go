package couponClaim

import (
	"net/http"

	"github.com/dalikewara/test-flash-sale/common"
	"github.com/dalikewara/test-flash-sale/domain"
	"github.com/gofiber/fiber/v2"
)

type HttpServiceFiberV1 struct {
	couponClaimUseCase domain.CouponClaimUseCase
}

func (h *HttpServiceFiberV1) Claim(f *fiber.Ctx) error {
	ctx := f.Context()

	var input domain.CouponClaimInputClaim

	if err := f.BodyParser(&input); err != nil {
		httpStatus, responseBody := common.NewResponseJSONError(common.ErrInvalidRequestPayload.AddDebug(err).Log(), nil)

		return f.Status(httpStatus).JSON(responseBody)
	}

	if err := h.couponClaimUseCase.ClaimCtx(ctx, input); err != nil {
		httpStatus, responseBody := common.NewResponseJSONError(err, nil)

		return f.Status(httpStatus).JSON(responseBody)
	}

	return f.Status(http.StatusOK).JSON(common.NewResponseJSONSuccess(nil))
}

func NewHttpServiceFiberV1(couponClaimUseCase domain.CouponClaimUseCase) *HttpServiceFiberV1 {
	return &HttpServiceFiberV1{
		couponClaimUseCase: couponClaimUseCase,
	}
}
