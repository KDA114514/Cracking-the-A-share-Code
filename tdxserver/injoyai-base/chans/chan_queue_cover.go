package chans

import (
	"errors"
	"github.com/injoyai/base/types"
	"time"
)

func NewQueueCover[T any](cap int) QueueCover[T] {
	if cap <= 0 {
		cap = 1
	}
	return make(QueueCover[T], cap)
}

type QueueCover[T any] types.Chan[T]

func (c QueueCover[T]) Append(data T) {
	select {
	case c <- data:
	default:
		select {
		case <-c:
		default:
		}
		c.Append(data)
	}
}

func (c QueueCover[T]) Len() int {
	return len(c)
}

func (c QueueCover[T]) Cap() int {
	return cap(c)
}

func (c QueueCover[T]) Pop() any {
	data := <-c
	return data
}

func (c QueueCover[T]) PopMust() any {
	data := <-c
	return data
}

func (c QueueCover[T]) PopTimeout(timeout time.Duration) (T, error) {
	select {
	case data := <-c:
		return data, nil
	case <-time.After(timeout):
		var zero T
		return zero, errors.New("取出数据超时")
	}
}

func (c QueueCover[T]) PopTry() (T, bool) {
	select {
	case data := <-c:
		return data, true
	default:
		var zero T
		return zero, false
	}
}
