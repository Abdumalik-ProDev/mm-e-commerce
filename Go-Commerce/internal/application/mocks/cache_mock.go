package mocks

import (
	"context"
	"time"
)

type CacheMock struct {
	GetFn  func(ctx context.Context, key string) (string, error)
	SetFn  func(ctx context.Context, key, value string, ttl time.Duration) error
	DelFn  func(ctx context.Context, keys ...string) error
	IncrFn func(ctx context.Context, key string) (int64, error)
}

func (m *CacheMock) Get(ctx context.Context, key string) (string, error) {
	return m.GetFn(ctx, key)
}

func (m *CacheMock) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return m.SetFn(ctx, key, value, ttl)
}

func (m *CacheMock) Del(ctx context.Context, keys ...string) error {
	return m.DelFn(ctx, keys...)
}

func (m *CacheMock) Incr(ctx context.Context, key string) (int64, error) {
	return m.IncrFn(ctx, key)
}
