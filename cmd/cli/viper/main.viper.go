package main

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
	Server struct {
		Port int `mapstructure:"port"`
	} `mapstructure:"server"`
	Databases []struct {
		User     string `mapstructure:"user"`
		Password string `mapstructure:"password"`
		Host     string `mapstructure:"host"`
	} `mapstructure:"databases"`
}

func main() {
	viper := viper.New()
	viper.AddConfigPath("./configs/")
	viper.SetConfigName("local") //ten file
	viper.SetConfigType("yaml")

	// real configuration
	err := viper.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("failed to read configuration %e", err))
	}

	// rea server configuration
	fmt.Println("Server Port::", viper.GetInt("server.port"))
	fmt.Println("Server Key::", viper.GetString("security.jwt.key"))

	// configure structure
	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		fmt.Printf("Unable to devode configuration %v", err)
	}

	fmt.Println("Config port:: ", config.Server.Port)

	for _, db := range config.Databases {
		fmt.Printf("datanse User: %s, password: %s, username: %s", db.User, db.Password, db.Host)
	}
}
