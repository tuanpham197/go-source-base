package impl

import (
	"context"

	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/database"
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/models"
)

type sUserLogin struct {
	r *database.Queries
}

func NewUserLoginImpl(r *database.Queries) *sUserLogin {
	return &sUserLogin{
		r: r,
	}
}

func (s *sUserLogin) Login(ctx context.Context, in *models.LoginInput) (codeResult int, out models.LoginOutput, err error) {

	panic("unimplemented")
}

func (s *sUserLogin) Register(ctx context.Context, in *models.RegisterInput) (codeResult int, err error) {
	panic("unimplemented")
}

func (s *sUserLogin) VerifyOTP(ctx context.Context, in *models.VerifyInput) (out models.VerifyOTPOutput, err error) {
	panic("unimplemented")
}

// UpdatePassword implements service.IUserLogin.
func (s *sUserLogin) UpdatePassword(ctx context.Context, token, password string) (userId int, err error) {
	panic("unimplemented")
}
