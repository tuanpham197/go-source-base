//go:build wireinject

package wire

import (
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/controller"
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/repo"
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/service"

	"github.com/google/wire"
)

func InitializeUserWire() (*controller.UserController, error) {
	wire.Build(
		repo.NewUserRepository,
		repo.NewUserAuthRepository,
		service.NewUserService,
		controller.NewUserController,
	)

	return new(controller.UserController), nil
}
