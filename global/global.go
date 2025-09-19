package global

import (
	"database/sql"

	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/pkg/logger"
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/pkg/setting"

	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"gorm.io/gorm"
)

var (
	Config        setting.Config
	Logger        *logger.LoggerZap
	Mdb           *gorm.DB
	Rdb           *redis.Client
	Mdbc          *sql.DB
	KafkaProducer *kafka.Writer
)
