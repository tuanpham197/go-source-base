package initialize

import (
	"fmt"

	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/global"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Run() *gin.Engine {
	LoadConfig()
	fmt.Println("Load config mysql", global.Config.Mysql.Dbname)
	InitLogger()

	global.Logger.Info("Logger info", zap.String("ok", "oke"))

	// InitMySql()

	InitMySqlc()

	InitServiceInterface()

	InitRedis()

	// InitKafka()

	// Run router
	r := InitRouter()

	return r
}
