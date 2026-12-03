# Go Redis and Algorithm Practice

A collection of small Go programs for practicing Redis commands, transactions,
and algorithms.

## Requirements

- Go
- Redis running locally on port `6379`
- Docker, if you want to run Redis in a container

## Setup

From the project root, initialize a Go module if you haven't already:

```bash
go mod init example.com/redis-practice
go get github.com/redis/go-redis/v9
```

Start Redis with Docker:

```bash
docker run --name redis-practice -p 6379:6379 -d redis:7
```

Check the connection:

```bash
docker exec redis-practice redis-cli ping
```

Expected output:

```text
PONG
```

If you already have Redis running locally, you can skip the Docker steps.

## Project structure

```text
.
├── cmd/
│   └── api/
│       └── main.go       # Redis strings, counter, hash, and list examples
├── example/
│   └── main.go           # Capped recent-activity list
├── sortedlust/
│   └── main.go           # Sorted-set leaderboard example
├── challenge tank/
│   └── main.go           # Container With Most Water attempt
├── go.mod
└── README.md
```

The folder names above follow the names in the shared code. Adjust them if your
actual folder names differ. Despite its path, `cmd/api` currently runs a
command-line demo; it does not start an HTTP API.

## 1. Redis basics: `cmd/api`

```bash
go run ./cmd/api
```

This program:

1. Connects to Redis and sends `PING`.
2. Stores a subscription string with a seven-second TTL.
3. Increments a temporary counter using a Lua script.
4. Writes and reads user fields in a Redis hash.
5. Creates a task list, reads it, and pops its first item.

The counter loop takes approximately 20 seconds to complete. The script sets
the counter's TTL when the incremented value is `1`. The hash expires after
10 minutes; the list has no TTL.

## 2. Recent activity: `example`

```bash
go run ./example
```

This example records a user's recent activity in a Redis list.

It uses `TxPipelined` to:

1. Add the newest activity with `LPush`.
2. Keep up to five items with `LTrim`.
3. Reset the list's TTL to 10 seconds.

The most recent activity appears first. After 10 seconds without another write,
Redis deletes the list key.

## 3. Leaderboard: `sortedlust`

```bash
go run ./sortedlust
```

This example uses a Redis sorted set to:

- Add players and scores with `ZAdd`.
- Increment a score with `ZIncrBy`.
- Read players in descending score order.
- Find Bob's rank.

**Current behavior:** The code increments `john`, although the comment and
output label say Alice. Because John is not initially in the set, Redis adds
him with a score of 75. Change `"john"` to `"alice"` to increment Alice's
score from 100 to 175.

## 4. Algorithm challenge: Container With Most Water

The challenge folder contains an attempt at finding the maximum water held
between two vertical lines.

Run it by passing its file directly; quote the path because it contains a space:

```bash
go run "./challenge tank/main.go"
```

**Current status:** The shared implementation does not yet calculate the
correct area. The formula is:

```text
area = min(left height, right height) × distance between the walls
```

The standard two-pointer solution runs in **O(n)** time and uses **O(1)**
extra space. For the sample input
`[1, 8, 6, 2, 5, 4, 8, 3, 7]`, the expected maximum is `49`.

## Important notes

- These examples write to local Redis. The `cmd/api` and `sortedlust` demos
  delete their `tasks` and `leaderboard` keys respectively before recreating
  them. Use a dedicated Redis instance for practice.
- Running an example again can reuse existing keys until they expire or are
  deleted.
- `TxPipelined` prevents other clients' commands from interleaving during the
  transaction, but Redis transactions do not roll back command errors.

## Stop Redis

```bash
docker stop redis-practice
```

To remove the practice container:

```bash
docker rm redis-practice
```
