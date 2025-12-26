package util

import (
	"admin-api/common/constant"
	"admin-api/pkg/redis"
	"context"
	"log"
	"time"
)

type RedisStore struct{}

var ctx = context.Background()

// Set 存验证码
func (r *RedisStore) Set(id string, value string) error {
	key := constant.LOGIN_CODE + id
	err := redis.RedisDb.Set(ctx, key, value, time.Minute*5).Err()
	if err != nil {
		log.Println(err.Error())
		return err
	}
	return nil
}

// Get 获取验证码
func (r *RedisStore) Get(id string, clear bool) string {
	key := constant.LOGIN_CODE + id
	val, err := redis.RedisDb.Get(ctx, key).Result()
	if err != nil {
		log.Println(err.Error())
	}
	return val
}

//检验验证码
func (r *RedisStore) Verify(id string, answer string, clear bool) bool {
	store := RedisStore{}
	v := store.Get(id, clear)
	if v == answer && v != "" {
		if clear {
			key := constant.LOGIN_CODE + id
			redis.RedisDb.Del(ctx, key)
		}
		return true
	}
	return false
}
