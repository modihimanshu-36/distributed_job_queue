package main

import (
	"context"
	service "distributed-job-queue/internal/api"
	"distributed-job-queue/internal/queue"
	"fmt"
	"os"

	"github.com/redis/go-redis/v9"
)

func main() {
	opts := &redis.Options{
		Addr:     "redis-12456.crce206.ap-south-1-1.ec2.cloud.redislabs.com:12456",
		Username: "default",
		Password: "QFEsroa1KPUaELtugROBc9YqXWBKOb27",
		DB:       0,
	}

	rdb := redis.NewClient(opts)

	ctx := context.Background()

	if err := rdb.Ping(ctx).Err(); err != nil {
		fmt.Println("Redis connection failed:", err)
		os.Exit(1)
	}

	queue.Init(rdb)
	fmt.Println("CONNECTION WITH REDIS ESTABISHED")

	server := service.New()
	err := service.Start(server)

	if err != nil {
		fmt.Println("Failed to start server with error:", err)
		return
	}

}
