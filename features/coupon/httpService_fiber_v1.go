package coupon

import (
	"net/http"

	"github.com/dalikewara/test-flash-sale/common"
	"github.com/dalikewara/test-flash-sale/domain"
	"github.com/gofiber/fiber/v2"
)

type HttpServiceFiberV1 struct {
	couponUseCase domain.CouponUseCase
}

func (h *HttpServiceFiberV1) GetDetail(f *fiber.Ctx) error {
	ctx := f.Context()

	var input domain.CouponInputGetDetail

	if err := f.ParamsParser(&input); err != nil {
		httpStatus, responseBody := common.NewResponseJSONError(common.ErrInvalidRequestPayload.AddDebug(err).Log(), nil)

		return f.Status(httpStatus).JSON(responseBody)
	}

	result, err := h.couponUseCase.GetDetailCtx(ctx, input)
	if err != nil {
		httpStatus, responseBody := common.NewResponseJSONError(err, nil)

		return f.Status(httpStatus).JSON(responseBody)
	}

	return f.Status(http.StatusOK).JSON(common.NewResponseJSONSuccess(result))
}

func (h *HttpServiceFiberV1) Create(f *fiber.Ctx) error {
	ctx := f.Context()

	var input domain.CouponInputCreate

	if err := f.BodyParser(&input); err != nil {
		httpStatus, responseBody := common.NewResponseJSONError(common.ErrInvalidRequestPayload.AddDebug(err).Log(), nil)

		return f.Status(httpStatus).JSON(responseBody)
	}

	if err := h.couponUseCase.CreateCtx(ctx, input); err != nil {
		httpStatus, responseBody := common.NewResponseJSONError(err, nil)

		return f.Status(httpStatus).JSON(responseBody)
	}

	return f.Status(http.StatusCreated).JSON(common.NewResponseJSONSuccess(nil))
}

func NewHttpServiceFiberV1(couponUseCase domain.CouponUseCase) *HttpServiceFiberV1 {
	return &HttpServiceFiberV1{
		couponUseCase: couponUseCase,
	}
}
