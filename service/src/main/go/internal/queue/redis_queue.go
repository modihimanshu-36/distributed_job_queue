package queue

import (
	"context"

	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client
var queueName = "jobs_queue"

func Init(client *redis.Client) {
	rdb = client
}

func Enqueue(ctx context.Context, data []byte) error {
	return rdb.LPush(ctx, queueName, data).Err()
}
