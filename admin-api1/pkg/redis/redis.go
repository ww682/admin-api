package redis

import (
	"admin-api/common/config"
	"context"
	"github.com/go-redis/redis/v8"
	"log"
)

var (
	RedisDb *redis.Client
)

func SetupRedisDb() error {
	var ctx = context.Background()
	RedisDb = redis.NewClient(&redis.Options{
		Addr:     config.Config.Redis.Address,
		Password: config.Config.Redis.Password,
		DB:       9,
	})
	_, err := RedisDb.Ping(ctx).Result()
	if err != nil {
		log.Printf("redis连接失败：%v", err)
		return err
	}
	log.Println("redis连接成功")
	return nil
}
