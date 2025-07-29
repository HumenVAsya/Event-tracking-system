package cache

import (
	"time"
	"context"
)

type Cache[T any] interface {
	Get(ctx context.Context, key string) (T, bool)
	Set(ctx context.Context, key string, value T, duration time.Duration) error
	Delete(ctx context.Context, key string) bool
	Contains(ctx context.Context, key string) bool
	Clear(ctx context.Context) error
	Keys(ctx context.Context) []string
	Close(ctx context.Context) error
}