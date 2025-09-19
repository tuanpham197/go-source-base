package initialize

import (
	"log"

	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/global"

	"github.com/segmentio/kafka-go"
)

// Init kafka producer
var KafkaProducer *kafka.Writer

func InitKafka() {
	global.KafkaProducer = &kafka.Writer{
		Addr:     kafka.TCP("kafka:9092"),
		Topic:    "otp-auth-topic",
		Balancer: &kafka.LeastBytes{},
	}
}

func CloseKafka() {
	if err := global.KafkaProducer.Close(); err != nil {
		log.Fatalf("Fail to close kafka producer: %v", err)
	}
}
