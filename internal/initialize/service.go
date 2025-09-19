package initialize

import (
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/global"
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/database"
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/service"
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/service/impl"
)

func InitServiceInterface() {
	query := database.New(global.Mdbc)

	// user service interface
	service.InitUserLogin(impl.NewUserLoginImpl(query))
}
