package chans

import (
	"github.com/injoyai/base/types"
	"time"
)

func Range[T types.Integer](n T, m ...T) <-chan T {
	start, end, step := T(0), n, T(1)
	switch len(m) {
	case 0:
	case 1:
		start, end = n, m[0]
	default:
		start, end, step = n, m[0], m[1]
	}
	c := make(chan T)
	go func() {
		for i := start; i < end; i += step {
			c <- i
		}
		close(c)
	}()
	return c
}

func TraverseInterval(interval time.Duration) <-chan int {
	return Traverse(-1, interval)
}

func TraverseCount[T types.Integer](num T) <-chan T {
	return Traverse(num)
}

func Traverse[T types.Integer](num T, interval ...time.Duration) <-chan T {
	c := make(chan T)
	go func() {
		for i := T(0); ; i++ {
			if num >= 0 && i >= num {
				break
			}
			if len(interval) > 0 && interval[0] > 0 {
				time.Sleep(interval[0])
			}
			c <- i
		}
		close(c)
	}()
	return c
}

func Count[T types.Integer](num T, interval ...time.Duration) <-chan T {
	return Traverse(num, interval...)
}
