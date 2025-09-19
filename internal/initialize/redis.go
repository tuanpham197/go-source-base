package initialize

import (
	"context"
	"fmt"

	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/global"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

var ctx = context.Background()

func InitRedis() {

	r := global.Config.Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%v", r.Host, r.Port),
		Password: r.Password, // no password set
		DB:       r.Database, // use default DB
		PoolSize: 10,         // 10 connect cho mỗi cpu khả dụng go max process
	})

	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		global.Logger.Error("Redis connection error", zap.Error(err))
	}

	global.Rdb = rdb

	runExample()
}

func runExample() {
	err := global.Rdb.Set(ctx, "score", 200, 0).Err()
	if err != nil {
		fmt.Println("error redis setting: ", zap.Error(err))
		return
	}

	value, err := global.Rdb.Get(ctx, "score").Result()

	if err != nil {
		fmt.Println("error redis getting: ", zap.Error(err))

		return
	}

	global.Logger.Info("Value example redis2: ", zap.String("score", value))
}
