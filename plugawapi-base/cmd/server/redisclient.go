package main

import (
	"context"
	"encoding/json"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

type redisClient struct {
	rdb *redis.Client
}

func newRedisClient() *redisClient {
	url := os.Getenv("REDIS_URL")
	if url == "" {
		return nil
	}
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil
	}
	rdb := redis.NewClient(opts)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil
	}
	return &redisClient{rdb: rdb}
}

func (rc *redisClient) cacheSet(key string, val any, ttl time.Duration) {
	if rc == nil {
		return
	}
	b, _ := json.Marshal(val)
	rc.rdb.Set(context.Background(), "cache:"+key, b, ttl)
}

func (rc *redisClient) cacheGet(key string, out any) bool {
	if rc == nil {
		return false
	}
	b, err := rc.rdb.Get(context.Background(), "cache:"+key).Bytes()
	if err != nil {
		return false
	}
	return json.Unmarshal(b, out) == nil
}

func (rc *redisClient) dlqPush(payload []byte) {
	if rc == nil {
		return
	}
	rc.rdb.LPush(context.Background(), "dlq:webhooks", payload)
}

func (rc *redisClient) dlqPop() []byte {
	if rc == nil {
		return nil
	}
	res, err := rc.rdb.RPop(context.Background(), "dlq:webhooks").Bytes()
	if err != nil {
		return nil
	}
	return res
}

func (rc *redisClient) close() {
	if rc != nil && rc.rdb != nil {
		rc.rdb.Close()
	}
}
