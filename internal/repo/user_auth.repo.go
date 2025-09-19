package repo

import (
	"fmt"
	"time"

	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/global"
)

type IUserAuthRepository interface {
	AddOtp(email string, otp int, expirationTime int64) error
}

type userAuthRepository struct{}

// AddOtp implements IUserAuthRepository.
func (u *userAuthRepository) AddOtp(hashEmail string, otp int, expirationTime int64) error {
	key := fmt.Sprintf("user:%s:otp", hashEmail)
	return global.Rdb.SetEx(ctx, key, otp, time.Duration(expirationTime)).Err()
}

func NewUserAuthRepository() IUserAuthRepository {
	return &userAuthRepository{}
}
