package types

import (
	"context"
	"io"
	"time"
)

type Comparable interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
	~float32 | ~float64 |
	~string
}

type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

type Floater interface {
	~float32 | ~float64
}

type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
	~float32 | ~float64
}

type Signaler interface {
	Done() <-chan struct{}
	Err() error
}

type Doner interface {
	Done() <-chan struct{}
}

type Sorter interface {
	Len() int
	Swap(i, j int)
}

type Closer interface {
	io.Closer
	Closed() bool
	CloseWithErr(err error) error
}

type Runner interface {
	Run(ctx context.Context) error
	Running() bool
}

type Cacher[K comparable, V any] interface {
	Get(key K) (V, error)

	Set(key K, value V, expiration ...time.Duration) error

	Del(key K) error
}

type Mapper[K comparable, V any] interface {
	Get(key K) (V, bool)

	Set(key K, value V)

	Del(key K)

	Range(func(K, V) bool)
}
