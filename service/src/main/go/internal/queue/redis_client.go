package queue

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

func Connect_to_redis(opts *redis.Options) error {
	ctx := context.Background()

	rdb := redis.NewClient(opts)

	rdb.Set(ctx, "foo", "hello himanshu", 0)
	result, err := rdb.Get(ctx, "foo").Result()

	if err != nil {
		fmt.Println("Connection With redis failed")
		return err
	}
	fmt.Println("CONNECTION WITH REDIS ESTABISHED")
	fmt.Println(result)
	return nil
}
