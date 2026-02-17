package mocks

import "context"

type PubSubMock struct {
	PublishFn   func(ctx context.Context, channel string, payload []byte) error
	SubscribeFn func(ctx context.Context, channel string) (<-chan []byte, <-chan error)
}

func (m *PubSubMock) Publish(ctx context.Context, channel string, payload []byte) error {
	return m.PublishFn(ctx, channel, payload)
}

func (m *PubSubMock) Subscribe(ctx context.Context, channel string) (<-chan []byte, <-chan error) {
	return m.SubscribeFn(ctx, channel)
}
