package main

import (
	"fmt"
	"os"

	"github.com/redis/go-redis/v9"
)

func redisOptionsFromEnv() (*redis.Options, error) {
	options := &redis.Options{Addr: os.Getenv("REDIS_ADDR")}
	if redisURL := os.Getenv("REDIS_URL"); redisURL != "" {
		var err error
		options, err = redis.ParseURL(redisURL)
		if err != nil {
			// Parse errors can contain the URL, including its password.
			return nil, fmt.Errorf("invalid REDIS_URL: check scheme, host, port and parameters")
		}
	}

	options.Protocol = 2
	options.ContextTimeoutEnabled = true
	return options, nil
}
