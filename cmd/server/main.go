package main

import (
	_ "git.z-cloud.com.vn/z-cloud/z-erp-internal-be/docs/swag"
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/global"
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/initialize"

	swaggerFiles "github.com/swaggo/files"     // swagger embed files
	ginSwagger "github.com/swaggo/gin-swagger" // gin-swagger middleware
	"go.uber.org/zap"
	// swagger embed files
)

// @title           Z-ERP-INTERNAL API
// @version         1.0
// @description     This is a sample server celler server.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.basic  BasicAuth

// @externalDocs.description  OpenAPI
// @externalDocs.url          https://swagger.io/resources/open-api/
func main() {
	r := initialize.Run()

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	err := r.Run()
	if err != nil {
		global.Logger.Info("Logger info", zap.String("start_server", "Error to start Server"))
	}
}
