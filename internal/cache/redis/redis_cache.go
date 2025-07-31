package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
)

// T must be a type that can be JSON marshaled/unmarshaled.
type RedisCache[T any] struct {
	client *redis.Client
	prefix string
	logger logger.Interface
}

func NewRedisCache[T any](client *redis.Client, prefix string, logger logger.Interface) *RedisCache[T] {
	return &RedisCache[T]{
		client: client,
		prefix: prefix,
		logger: logger,
	}
}

func (rc *RedisCache[T]) getKey(key string) string {
	if rc.prefix == "" {
		return key
	}
	return fmt.Sprintf("%s:%s", rc.prefix, key)
}

func (rc *RedisCache[T]) Get(ctx context.Context, key string) (T, bool) {
	fullKey := rc.getKey(key)
	val, err := rc.client.Get(ctx, fullKey).Bytes()
	var zero T

	if err != nil {
		if errors.Is(err, redis.Nil) {
			return zero, false
		}
		rc.logger.Error(ctx, "Redis Get error", "key", fullKey, "error", err)
		return zero, false
	}

	var data T
	if err := json.Unmarshal(val, &data); err != nil {
		rc.logger.Error(ctx, "JSON Unmarshal error", "key", fullKey, "error", err)
		return zero, false
	}

	rc.logger.Debug(ctx, "Redis Get successful", "key", fullKey, "data", data)
	return data, true
}

// If duration is 0, the item never expires. If duration is negative, the item expires immediately.
func (rc *RedisCache[T]) Set(ctx context.Context, key string, value T, duration time.Duration) error {
	fullKey := rc.getKey(key)

	jsonValue, err := json.Marshal(value)
	if err != nil {
		rc.logger.Error(ctx, "JSON Marshal error", "key", fullKey, "error", err)
		return fmt.Errorf("failed to marshal value to JSON: %w", err)
	}

	cmd := rc.client.Set(ctx, fullKey, jsonValue, duration)
	if cmd.Err() != nil {
		rc.logger.Error(ctx, "Redis Set error", "key", fullKey, "error", cmd.Err())
		return fmt.Errorf("failed to set key '%s' in Redis: %w", fullKey, cmd.Err())
	}

	rc.logger.Debug(ctx, "Redis Set successful", "key", fullKey, "value", value, "duration", duration)
	return nil
}

func (rc *RedisCache[T]) Delete(ctx context.Context, key string) bool {
	fullKey := rc.getKey(key)
	cmd := rc.client.Del(ctx, fullKey)
	if cmd.Err() != nil {
		rc.logger.Error(ctx, "Redis Delete error", "key", fullKey, "error", cmd.Err())
		return false
	}

	rc.logger.Debug(ctx, "Redis Delete successful", "key", fullKey)
	return cmd.Val() > 0
}

func (rc *RedisCache[T]) Contains(ctx context.Context, key string) bool {
	fullKey := rc.getKey(key)
	cmd := rc.client.Exists(ctx, fullKey)
	if cmd.Err() != nil {
		rc.logger.Error(ctx, "Redis Contains error", "key", fullKey, "error", cmd.Err())
		return false
	}
	return cmd.Val() == 1
}

func (rc *RedisCache[T]) Clear(ctx context.Context) error {
	if rc.prefix == "" {
		rc.logger.Warn(ctx, "Clearing Redis cache without a prefix will delete all keys in the database")
		return rc.client.FlushDB(ctx).Err()
	}

	var cursor uint64
	var keys []string
	var err error

	for {
		keys, cursor, err = rc.client.Scan(ctx, cursor, rc.prefix+"*", 100).Result()
		if err != nil {
			rc.logger.Error(ctx, "failed to scan keys in Redis", "error", err)
			return fmt.Errorf("failed to scan keys in Redis: %w", err)
		}

		if len(keys) > 0 {
			delCmd := rc.client.Del(ctx, keys...)
			if delCmd.Err() != nil {
				rc.logger.Error(ctx, "failed to delete scanned keys from Redis", "keys", keys, "error", delCmd.Err())
				return fmt.Errorf("failed to delete scanned keys from Redis: %w", delCmd.Err())
			}
		}

		if cursor == 0 {
			break
		}
	}
	rc.logger.Debug(ctx, "Redis cache cleared", "prefix", rc.prefix)
	return nil
}

func (rc *RedisCache[T]) Keys(ctx context.Context) []string {
	var allKeys []string
	var cursor uint64

	pattern := rc.prefix + "*"

	for {
		keys, nextCursor, err := rc.client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			rc.logger.Error(ctx, "failed to scan keys in Redis", "error", err)
			return nil
		}

		for _, k := range keys {
			if rc.prefix != "" && strings.HasPrefix(k, rc.prefix+":") {
				allKeys = append(allKeys, strings.TrimPrefix(k, rc.prefix+":"))
			} else {
				allKeys = append(allKeys, k)
			}
		}

		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
	rc.logger.Debug(ctx, "Redis keys retrieved", "count", len(allKeys), "prefix", rc.prefix)
	return allKeys
}

func (rc *RedisCache[T]) Close(ctx context.Context) error {
	return rc.client.Close()
}
