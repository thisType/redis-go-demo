package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

func recordRecentActivity(
	ctx context.Context,
	rdb *redis.Client,
	userID string,
	activity string,
	maxItems int64,
	ttl time.Duration,
) error {

	key := "activity:user:" + userID

	_, err := rdb.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		// 1. Prepend the newest activity to the left (index 0).
		pipe.LPush(ctx, key, activity)
		// 2. Keep only indices 0 through maxItems-1, discarding older ones.
		pipe.LTrim(ctx, key, 0, maxItems-1)
		// 3. Reset the TTL on the whole list.
		pipe.Expire(ctx, key, ttl)
		return nil
	})
	return err

}

func main() {
	ctx := context.Background()

	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer func() {
		err := rdb.Close()
		if err != nil {
			log.Fatalf("Error closing the Redis database! %s", err.Error())
		}
	}()

	result, err := rdb.Ping(ctx).Result()

	if !errors.Is(err, nil) {
		log.Fatalf("Error ping the database! %s", err.Error())
	}

	fmt.Printf("Redis says %v \n", result)

	const userid = "123"

	jobs := []string{"message", "status", "typing", "statusview", "statuslike"}

	for job, value := range jobs {
		err = recordRecentActivity(ctx, rdb, userid, value, 5, time.Second*10)

		if err != nil {
			log.Fatalf("Something went wrong adding, %v", job)
		}
	}

	activities, err := rdb.LRange(ctx, "activity:user:123", 0, -1).Result()
	if err != nil {
		log.Fatal("Unable to read job items!")
	}

	fmt.Print("Activities", activities)
}
