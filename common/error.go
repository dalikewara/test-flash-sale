package common

import (
	"net/http"

	"github.com/dalikewara/typego"
)

func ExtractError(err error) typego.Error {
	return typego.NewErrorFromError(err)
}

var ErrDBGeneral = typego.NewError("01", "Internal Server Error").AddDebug("General Database error").SetHttpStatus(http.StatusInternalServerError)
var ErrInvalidRequestPayload = typego.NewError("02", "Invalid Request Payload").SetHttpStatus(http.StatusBadRequest)
var ErrCouponNotFound = typego.NewError("03", "Coupon Not Found").SetHttpStatus(http.StatusBadRequest)
var ErrCouponAlreadyClaimed = typego.NewError("04", "Coupon Already Claimed").SetHttpStatus(http.StatusConflict)
var ErrNoDataToBeInserted = typego.NewError("05", "No Data To Be Inserted").SetHttpStatus(http.StatusBadRequest)
var ErrNoDataToBeClaimed = typego.NewError("06", "No Data To Be Claimed").SetHttpStatus(http.StatusBadRequest)
var ErrCouponQuotaExceeded = typego.NewError("07", "Coupon Quota Exceeded").SetHttpStatus(http.StatusBadRequest)
var ErrCouponAlreadyExists = typego.NewError("08", "Coupon Already Exists").SetHttpStatus(http.StatusConflict)
