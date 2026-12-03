package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

/*
This is an intense-p code
*/
const (
	key_subscription = "subscription"
	request_user     = "userid:123"
	user_details     = "user:123"
)

var incrementWithTTL = redis.NewScript(`
	local count = redis.call("INCR", KEYS[1])
	if count == 1 then
		redis.call("EXPIRE", KEYS[1], ARGV[1])
	end
	return count
`)

func incrementCounter(ctx context.Context, rdb *redis.Client, key string, ttlInSeconds int) (int64, error) {
	if ttlInSeconds <= 0 {
		return 0, fmt.Errorf("TTL must be greater than zero")
	}

	return incrementWithTTL.Run(
		ctx,
		rdb,
		[]string{key},
		ttlInSeconds,
	).Int64()

}

func main() {

	ctx := context.Background()

	// connect to redis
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

	// add a key
	err = rdb.Set(ctx, key_subscription, "subscription is active", time.Second*7).Err()
	if !errors.Is(err, nil) {
		log.Fatalf("Error adding the key! %s", err.Error())
	}

	// read the key back

	result, err = rdb.Get(ctx, key_subscription).Result()
	switch {
	case errors.Is(err, redis.Nil):
		fmt.Print("Key doesnt exist")
	case err != nil:
		fmt.Printf("Error reading the key! %s", err.Error())
	default:
		fmt.Printf("%s has a value of %s \n", key_subscription, result)
	}

	// trying refresh after 10seconds
	var sum int64
	for {
		count, err := incrementCounter(ctx, rdb, request_user, 10)
		sum++
		if err != nil {
			log.Fatal("incrementing counter:", err)
		}
		fmt.Printf("Count:%v", count)
		if sum > 20 {
			break
		}

		time.Sleep(time.Second)
	}

	fmt.Print("\n")

	// hashset
	rows, err := rdb.HSet(ctx, user_details, map[string]interface{}{
		"name":         "john",
		"subscription": 30,
	}).Result()

	if err != nil {
		log.Fatal("Error writing to map")
	}

	fmt.Printf("Fields added are %v \n", rows)
	// single field
	name, err := rdb.HGet(ctx, user_details, "name").Result()

	if errors.Is(err, redis.Nil) {
		fmt.Println("Key wasnt found")
	} else if err != nil {
		log.Fatal("Something went wrong reading the field!")
	} else {
		fmt.Printf("The Hashset name field value is %v", name)
	}

	// Read every field.
	user, err := rdb.HGetAll(ctx, user_details).Result()
	if err != nil {
		log.Fatal("getting user:", err)
	}
	fmt.Println("User:", user)

	// Expire the entire hash after 10 minutes.
	if err := rdb.Expire(ctx, user_details, 10*time.Minute).Err(); err != nil {
		log.Fatal("setting expiration:", err)
	}

	// list

	key := "tasks"

	// Start clean for this demo.
	rdb.Del(ctx, key)

	// 1. Add items to the right (tail) of the list.
	if err := rdb.RPush(ctx, key, "send-email", "generate-report", "backup-db").Err(); err != nil {
		log.Fatal("pushing tasks:", err)
	}

	// 2. Read all items (0 = start, -1 = end).
	tasks, err := rdb.LRange(ctx, key, 0, -1).Result()
	if err != nil {
		log.Fatal("reading tasks:", err)
	}
	fmt.Println("All tasks:", tasks)

	// 3. Pop the first item from the left (FIFO order).
	firstTask, err := rdb.LPop(ctx, key).Result()
	if err != nil {
		log.Fatal("popping task:", err)
	}
	fmt.Println("Popped:", firstTask)

	// 4. Check what remains in the list.
	remaining, err := rdb.LRange(ctx, key, 0, -1).Result()
	if err != nil {
		log.Fatal("reading remaining tasks:", err)
	}
	fmt.Println("Remaining tasks:", remaining)

	fmt.Print("Program exiting")

}
