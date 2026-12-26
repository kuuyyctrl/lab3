package redis

import (
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	expiretime = 1 * time.Hour
	RedisTask  *redis.Client
)

func Init() {
	RedisTask = redis.NewClient(&redis.Options{
		Addr: "127.0.0.1:6379",
		DB:   1,
	})
}
