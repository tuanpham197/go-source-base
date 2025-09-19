package controller

import (
	"fmt"

	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/vo"
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/pkg/response"

	"github.com/gin-gonic/gin"
)

type UserController struct {
}

func NewUserController(
) *UserController {
	return &UserController{
	}
}

func (uc *UserController) Register(c *gin.Context) {
	var req vo.UserRegistratorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(c, response.ErrCodeParamInvalid, err.Error())
		return
	}
	fmt.Printf("Email params: %s", req.Email)

	response.SuccessResponse(c, 200, nil)
}
