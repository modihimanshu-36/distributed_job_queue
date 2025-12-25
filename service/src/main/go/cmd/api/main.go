package main

import (
	"distributed-job-queue/internal/queue"
	"fmt"

	"github.com/redis/go-redis/v9"
)

func main() {
	opts := &redis.Options{
		Addr:     "redis-12456.crce206.ap-south-1-1.ec2.cloud.redislabs.com:12456",
		Username: "default",
		Password: "QFEsroa1KPUaELtugROBc9YqXWBKOb27",
		DB:       0,
	}

	err := queue.Connect_to_redis(opts)
	if err != nil {
		fmt.Println(err)
	}

}
