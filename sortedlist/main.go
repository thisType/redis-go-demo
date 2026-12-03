package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/redis/go-redis/v9"
)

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

	// sorted list
	const key = "leaderboard"
	rdb.Del(ctx, key)

	rows, err := rdb.ZAdd(ctx, key, redis.Z{Score: 100, Member: "alice"},
		redis.Z{Score: 150, Member: "bob"},
		redis.Z{Score: 50, Member: "charlie"},
	).Result()

	if err != nil {
		log.Fatalf("adding players, %s", err.Error())
	}

	fmt.Printf("Added %v items", rows)

	// 2. Atomically add 75 points to Alice's score (100 -> 175).
	newScore, err := rdb.ZIncrBy(ctx, key, 75, "john").Result()
	if err != nil {
		log.Fatal("incrementing score:", err)
	}
	fmt.Println("Alice's new score:", newScore)

	// 3. Get the Top 3 players (highest to lowest) with their scores.
	topPlayers, err := rdb.ZRevRangeWithScores(ctx, key, 0, 6).Result()
	if err != nil {
		log.Fatal("getting top players:", err)
	}

	fmt.Println("\n--- Top Players ---")
	for i, z := range topPlayers {
		// z.Member is an interface{}, usually a string.
		fmt.Printf("#%d: %v (%.0f pts)\n", i+1, z.Member, z.Score)
	}

	// 4. Get Bob's rank (0-based, highest to lowest).
	rank, err := rdb.ZRevRank(ctx, key, "bob").Result()
	if err != nil {
		log.Fatal("getting bob's rank:", err)
	}
	fmt.Printf("\nBob is rank #%d\n", rank+1) // Add 1 for human-readable r

}
