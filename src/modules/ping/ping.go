package ping

import (
	"context"
	"fmt"
	"log"

	"github.com/amsatrio/redis-cluster-client-demo/src/config"
)

var ctx = context.Background()

func Main() {
	client := config.GetRedisClient()
	pong, err := client.Ping(ctx).Result()
	if err != nil {
		log.Fatal("Error connecting to Redis:", err)
	}
	fmt.Println("Connected to Redis:", pong)
}
