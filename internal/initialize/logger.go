package initialize

import (
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/global"
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/pkg/logger"
)

func InitLogger() {
	global.Logger = logger.NewLogger(global.Config.Logger)
}
