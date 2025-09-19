package setting

type Config struct {
	Mysql  MySqlConfig  `mapstructure:"mysql"`
	Logger LoggerConfig `mapstructure:"logger"`
	Redis  RedisConfig  `mapstructure:"redis"`
	Server ServerConfig `mapstructure:"server"`
	Mail   MailConfig   `mapstructure:"mail"`
	JWT    JWTConfig    `mapstructure:"jwt"`
}

type ServerConfig struct {
	Port int    `mapstructure:"post"`
	Mode string `mapstructure:"mode"`
}

type MySqlConfig struct {
	Host               string `mapstructure:"host"`
	Port               string `mapstructure:"port"`
	Username           string `mapstructure:"username"`
	Password           string `mapstructure:"password"`
	Dbname             string `mapstructure:"dbname"`
	MaxIdleConns       int    `mapstructure:"maxIdleConns"`
	MaxOpenConns       int    `mapstructure:"maxOpenConns"`
	ConnectMaxLifeTime int    `mapstructure:"connectMaxLifeTime"`
}

type LoggerConfig struct {
	DefaultLevel string `mapstructure:"log_level"`
	Filename     string `mapstructure:"file_name"`
	MaxSize      int    `mapstructure:"max_size"`
	MaxBackups   int    `mapstructure:"max_backups"`
	MaxAge       int    `mapstructure:"max_age"`
	Compress     bool   `mapstructure:"compress"`
}

type PostgresqlConfig struct {
}

type MailConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	From     string `mapstructure:"from"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	Database int    `mapstructure:"database"`
}

type JWTConfig struct {
	TOKEN_HOUR_LIFESPAN uint   `mapstructure:"TOKEN_HOUR_LIFESPAN"`
	JWT_EXPIRATION      string `mapstructure:"JWT_EXPIRATION"`
	JWT_SECRET          string `mapstructure:"JWT_SECRET"`
}
