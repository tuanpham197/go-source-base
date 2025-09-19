package initialize

import (
	"fmt"

	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/global"

	"github.com/spf13/viper"
)

func LoadConfig() {
	viper := viper.New()
	viper.AddConfigPath("./configs/")
	viper.SetConfigName("local") //ten file
	viper.SetConfigType("yaml")

	// real configuration
	err := viper.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("failed to read configuration %e", err))
	}

	// read server configuration
	// fmt.Println("Server Port::", viper.GetInt("server.port"))
	// fmt.Println("Server key::", viper.GetString("security.jwt.key"))

	// configure structure
	if err := viper.Unmarshal(&global.Config); err != nil {
		fmt.Printf("Unable to devode configuration %v", err)
	}
}
