package events

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	rdb *redis.Client
}

func NewCache(redis *redis.Client) *Cache {
	return &Cache{rdb: redis}
}

const eventsKey string = "cache:events:list"

func (c Cache) ReadCacheEvents(ctx context.Context) ([]Event, bool, error) {
	cacheCtx, cancelCacheCtx := context.WithTimeout(ctx, 200*time.Millisecond)

	data, err := c.rdb.Get(cacheCtx, eventsKey).Bytes()
	cancelCacheCtx()

	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, false, nil
		}

		return nil, false, fmt.Errorf("redis error: %w", err)
	}

	var events []Event
	if err := json.Unmarshal(data, &events); err != nil {
		return nil, false, fmt.Errorf("unmarshal events: %w", err)
	}

	return events, true, nil
}

func (c Cache) SaveCacheEvents(ctx context.Context, events []Event) error {
	eventsByte, err := json.Marshal(events)
	if err != nil {
		return fmt.Errorf("marshal events:%w", err)
	}

	cacheCtx, cancelCacheCtx := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancelCacheCtx()

	err = c.rdb.Set(cacheCtx, eventsKey, eventsByte, 1*time.Minute).Err()
	if err != nil {
		return fmt.Errorf("redis set:%w", err)
	}

	return nil
}

func (c Cache) CacheInvalidation(ctx context.Context) error {
	cacheCtx, cancelCacheCtx := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancelCacheCtx()

	if err := c.rdb.Del(cacheCtx, eventsKey).Err(); err != nil {
		return fmt.Errorf("cache invalidation: %w", err)
	}

	return nil
}
