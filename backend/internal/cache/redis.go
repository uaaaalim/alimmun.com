package cache

import "github.com/redis/go-redis/v9"

func OpenRedis(rawURL string) (*redis.Client, error) {
	options, err := redis.ParseURL(rawURL)
	if err != nil {
		return nil, err
	}

	return redis.NewClient(options), nil
}
