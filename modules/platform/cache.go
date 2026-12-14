package platform

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/web"
)

// Cached remembers compute under a tenant-namespaced key for ttl. Two schools
// never share a value even when they pass the same key.
func Cached[T any](ctx context.Context, key string, ttl time.Duration, compute func(ctx context.Context) (T, error)) (T, error) {
	var zero T

	namespaced, err := cachedKey(ctx, key, ttl)
	if err != nil {
		return zero, err
	}

	return cache.Remember(ctx, namespaced, ttl, compute)
}

// ForgetCached removes a value stored by Cached with the same key and
// namespace.
func ForgetCached(ctx context.Context, key string) error {
	namespaced, err := cachedKey(ctx, key, time.Second)
	if err != nil {
		return err
	}

	return cache.Forget(ctx, namespaced)
}

func cachedKey(ctx context.Context, key string, ttl time.Duration) (string, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return "", web.Errorf(http.StatusUnprocessableEntity, "Key cache wajib diisi.")
	}
	if ttl <= 0 {
		return "", web.Errorf(http.StatusUnprocessableEntity, "TTL cache harus lebih dari 0.")
	}

	if school, ok := SchoolFrom(ctx); ok {
		return fmt.Sprintf("school:%d:%s", school.ID, key), nil
	}

	return "platform:" + key, nil
}
