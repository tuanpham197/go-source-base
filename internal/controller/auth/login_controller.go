package auth

import (
	"fmt"

	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/global"
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/models"
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/service"
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/pkg/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var CLogin = new(cUserLogin)

type cUserLogin struct{}

// Verify OTP
// @Summary      Verify OTP user login
// @Description  Verify OTP user login
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param		payload  body  model.VerifyInput  true  "Verify OTP"
// @Success      200  {object}  response.ResponseData
// @Failure      400  {object}  response.ErrorResponseData
// @Router       /users/verify-account  [post]
func (c *cUserLogin) VerifyOTP(ctx *gin.Context) {
	var params models.VerifyInput
	if err := ctx.ShouldBindJSON(&params); err != nil {
		response.ErrorResponse(ctx, response.ErrCodeParamInvalid, err.Error())
		return
	}

	result, err := service.UserLogin().VerifyOTP(ctx, &params)
	if err != nil {
		global.Logger.Error("Error verifying OTP", zap.Error(err))
		response.ErrorResponse(ctx, response.ErrInvalidOTP, err.Error())
		return
	}
	response.SuccessResponse(ctx, response.ErrCodeSuccess, result)
}

// Login godoc
// @Summary      Login
// @Description  Login user
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param		payload  body  model.LoginInput  true  "Verify OTP"
// @Success      200  {object}  response.ResponseData
// @Failure      400  {object}  response.ErrorResponseData
// @Router       /login  [post]
func (c *cUserLogin) Login(ctx *gin.Context) {

	var params models.LoginInput
	if err := ctx.ShouldBindJSON(&params); err != nil {
		response.ErrorResponse(ctx, response.ErrCodeParamInvalid, "LOI 1")
		return
	}

	codeResult, data, err := service.UserLogin().Login(ctx, &params)

	if err != nil {
		fmt.Print(err.Error())
		response.ErrorResponse(ctx, response.ErrCodeParamInvalid, "LOI 2")
		return
	}

	response.SuccessResponse(ctx, codeResult, data)
}

// Register godoc
// @Summary      LogRegisterin
// @Description  Register user
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param		 payload  body  model.RegisterInput  true  "Verify OTP"
// @Success      200  {object}  response.ResponseData
// @Failure      400  {object}  response.ErrorResponseData
// @Router       /users/register  [post]
func (c *cUserLogin) Register(ctx *gin.Context) {
	var params models.RegisterInput
	if err := ctx.ShouldBindJSON(&params); err != nil {
		response.ErrorResponse(ctx, response.ErrCodeParamInvalid, err.Error())
		return
	}

	codeStatus, err := service.UserLogin().Register(ctx, &params)
	if err != nil {
		global.Logger.Error("Error registering user OTP", zap.Error(err))
		response.ErrorResponse(ctx, codeStatus, err.Error())
		return
	}
	response.SuccessResponse(ctx, codeStatus, nil)
}

// UpdatePassword godoc
// @Summary      Update password
// @Description  Update password user
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param		 payload  body  model.UpdatePasswordRegisterInput  true  "Update password user"
// @Success      200  {object}  response.ResponseData
// @Failure      400  {object}  response.ErrorResponseData
// @Router       /users/change-password  [post]
func (c *cUserLogin) UpdatePassword(ctx *gin.Context) {
	var params models.UpdatePasswordRegisterInput
	if err := ctx.ShouldBindJSON(&params); err != nil {
		response.ErrorResponse(ctx, response.ErrCodeParamInvalid, err.Error())
		return
	}

	userId, err := service.UserLogin().UpdatePassword(ctx, params.UserToken, params.UserPassword)
	if err != nil {
		global.Logger.Error("Error updating password", zap.Error(err))
		response.ErrorResponse(ctx, response.ErrCodeParamInvalid, err.Error())
		return
	}
	response.SuccessResponse(ctx, response.ErrCodeSuccess, userId)
}
