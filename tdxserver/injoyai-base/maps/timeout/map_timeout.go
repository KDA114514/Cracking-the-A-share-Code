package timeout

import (
	"context"
	"time"

	"github.com/injoyai/base/maps"
)

func New() *Timeout {
	return NewGeneric[any]()
}

func NewGeneric[K comparable]() *Generic[K] {
	return &Generic[K]{
		interval:    time.Second * 10,
		timeout:     time.Minute,
		timeoutFunc: nil,
		m:           maps.NewGeneric[K, time.Time](),
	}
}

type Timeout = Generic[any]

type Generic[K comparable] struct {
	interval    time.Duration
	timeout     time.Duration
	timeoutFunc func(key K) error
	m           *maps.Generic[K, time.Time]
}

func (this *Generic[K]) SetDealFunc(fn func(key K) error) *Generic[K] {
	this.timeoutFunc = fn
	return this
}

func (this *Generic[K]) SetTimeout(timeout time.Duration) *Generic[K] {
	this.timeout = timeout
	return this
}

func (this *Generic[K]) SetInterval(interval time.Duration) *Generic[K] {
	this.interval = interval
	return this
}

func (this *Generic[K]) Keep(key K) {
	this.m.Set(key, time.Now())
}

func (this *Generic[K]) Del(key K) {
	this.m.Del(key)
}

func (this *Generic[K]) Run(ctx context.Context) {
	delKeys := []K{}
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(this.interval):
			now := time.Now()
			this.m.Range(func(key K, value time.Time) bool {
				if now.Sub(value) > this.timeout {
					if this.timeoutFunc != nil {
						if this.timeoutFunc(key) != nil {
							return true
						}
					}
					delKeys = append(delKeys, key)
				}
				return true
			})
			for _, key := range delKeys {
				this.m.Del(key)
			}
			delKeys = delKeys[:0]
		}
	}
}
