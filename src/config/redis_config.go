package config

import "github.com/redis/go-redis/v9"

func GetRedisClient() *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr:     "0.0.0.0:6379",
		Password: "",
		DB:       0,
	})
	return client
}
