package chans

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func NewTrunk[T any](num int, cap ...int) *Trunk[T] {
	t := &Trunk[T]{
		Entity:    NewEntity[T](num, cap...),
		subscribe: nil,
	}
	t.SetHandler(func(ctx context.Context, no, num int, data T) {
		for _, sub := range t.subscribe {
			if sub != nil && sub.fn != nil {
				sub.fn(ctx, data)
			}
		}
	})
	return t
}

type Trunk[T any] struct {
	*Entity[T]
	subscribe []*trunkSubscribe[T]
	sync.Mutex
}

func (this *Trunk[T]) Publish(data ...T) error {
	return this.Entity.Do(data...)
}

func (this *Trunk[T]) Subscribe(handler func(ctx context.Context, data T)) string {
	key := fmt.Sprintf("%p%d", handler, time.Now().UnixNano())
	this.subscribe = append(this.subscribe, &trunkSubscribe[T]{
		key: key,
		fn:  handler,
	})
	return key
}

func (this *Trunk[T]) Unsubscribe(key string) bool {
	if len(key) == 0 {
		return false
	}
	this.Lock()
	defer this.Unlock()
	for i, v := range this.subscribe {
		if v.key == key {
			this.subscribe = append(this.subscribe[:i], this.subscribe[i+1:]...)
			return true
		}
	}
	return false
}

type trunkSubscribe[T any] struct {
	key string
	fn  func(ctx context.Context, data T)
}
