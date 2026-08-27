package middleware

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"time"

	redis "github.com/redis/go-redis/v9"
	commontypes "github.com/thetroott/troott-common-go/types"
)

type Redis struct {
	Client *redis.Client
}

func ConnectRedis(ctx context.Context, options commontypes.RedisConnOptions) (*Redis, error) {
	config := &redis.Options{Addr: fmt.Sprintf("%s:%d", options.Host, options.Port), Username: options.User, Password: options.Password}
	if options.TLS {
		config.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	client := redis.NewClient(config)
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, err
	}
	return &Redis{Client: client}, nil
}

func (r *Redis) KeepData(ctx context.Context, data commontypes.RedisData, expiration time.Duration) error {
	encoded, err := json.Marshal(data.Value)
	if err != nil {
		return err
	}
	return r.Client.Set(ctx, data.Key, encoded, expiration).Err()
}

func (r *Redis) FetchData(ctx context.Context, key string, target any) (bool, error) {
	value, err := r.Client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, json.Unmarshal(value, target)
}

func (r *Redis) Close() error {
	if r == nil || r.Client == nil {
		return nil
	}
	return r.Client.Close()
}
