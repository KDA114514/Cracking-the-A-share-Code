package wait

import (
	"errors"
	"github.com/injoyai/base/maps"
	"github.com/injoyai/conv"
	"sync"
	"sync/atomic"
	"time"
)

var (
	once           sync.Once
	Default        *Entity
	defaultTimeout = time.Second * 30
)

func _default() *Entity {
	once.Do(func() {
		Default = New(defaultTimeout)
	})
	return Default
}

func Wait(key string, timeout ...time.Duration) (any, error) {
	return _default().Wait(key, timeout...)
}

func Sync(key string, timeout ...time.Duration) (any, error) {
	return _default().Sync(key, timeout...)
}

func Async(key string, f Handler[any], num int, timeout ...time.Duration) {
	_default().Async(key, f, num, timeout...)
}

func SetTimeout(t time.Duration) *Entity {
	return _default().SetTimeout(t)
}

func SetReuse(b ...bool) *Entity {
	return _default().SetReuse(b...)
}

func IsWait(key string) bool {
	return _default().IsWait(key)
}

func Done(key string, v any, err ...error) bool {
	return _default().Done(key, v, err...)
}


func New(timeout time.Duration) *Entity {
	return &Generic[any, any]{
		m:        maps.NewGeneric[any, *async[any]](),
		timeout:  timeout,
		reuse:    false,
		clearNum: 100,
	}
}

func NewGeneric[K comparable, V any](timeout time.Duration) *Generic[K, V] {
	return &Generic[K, V]{
		m:        maps.NewGeneric[K, *async[V]](),
		timeout:  timeout,
		reuse:    false,
		clearNum: 100,
	}
}

type Entity = Generic[any, any]

type Generic[K comparable, V any] struct {
	m        *maps.Generic[K, *async[V]]
	timeout  time.Duration
	reuse    bool
	clearNum int
}

func (this *Generic[K, V]) SetReuse(b ...bool) *Generic[K, V] {
	this.reuse = len(b) == 0 || b[0]
	return this
}

func (this *Generic[K, V]) SetTimeout(t time.Duration) *Generic[K, V] {
	this.timeout = t
	return this
}

func (this *Generic[K, V]) SetClearNum(num int) *Generic[K, V] {
	this.clearNum = num
	return this
}

func (this *Generic[K, V]) IsWait(key K) bool {
	return this.m.Exist(key)
}

func (this *Generic[K, V]) Wait(key K, timeouts ...time.Duration) (V, error) {
	return this.Sync(key, timeouts...)
}

func (this *Generic[K, V]) Sync(key K, timeouts ...time.Duration) (V, error) {
	timeout := conv.Default[time.Duration](this.timeout, timeouts...)
	w, _ := this.m.GetOrSetByHandler(key, func() (*async[V], error) {
		return newAsync[V](this.clearNum), nil
	})
	return w.sync(timeout, this.reuse)
}

func (this *Generic[K, V]) Async(key K, f Handler[V], num int, timeouts ...time.Duration) {
	timeout := conv.Default[time.Duration](this.timeout, timeouts...)
	w, _ := this.m.GetOrSetByHandler(key, func() (*async[V], error) {
		return newAsync[V](this.clearNum), nil
	})
	w.async(f, timeout, num)
}

func (this *Generic[K, V]) Done(key K, v V, err ...error) bool {
	w, ok := this.m.GetAndDel(key)
	if ok {
		w.done(v, err...)
	}
	return ok
}


type data[V any] struct {
	data V
	err  error
}

type Handler[V any] func(v V, e error)

func newAsync[V any](clearNum int) *async[V] {
	a := &async[V]{
		syncDone: make(chan struct{}, 1),
		clearNum: clearNum,
	}
	a.syncDone <- struct{}{}
	return a
}

type async[V any] struct {
	mu         sync.Mutex
	list       []*asyncItem[V]
	syncResult []chan *data[V]
	syncDone   chan struct{}
	number     int32
	clearNum   int
}

func (this *async[V]) result() <-chan *data[V] {
	c := make(chan *data[V], 1)
	this.mu.Lock()
	this.syncResult = append(this.syncResult, c)
	this.mu.Unlock()
	return c
}

func (this *async[V]) sync(timeout time.Duration, reuse bool) (v V, e error) {

	timer := time.NewTimer(timeout)
	if reuse {
		select {
		case <-this.syncDone:
			timer.Stop()
		case <-timer.C:
			var zero V
			return zero, errors.New("超时")
		case result := <-this.result():
			timer.Stop()
			return result.data, result.err
		}
	} else {
		select {
		case <-this.syncDone:
			timer.Stop()
		case <-timer.C:
			var zero V
			return zero, errors.New("超时")
		}
	}

	defer func() {
		this.mu.Lock()
		for _, c := range this.syncResult {
			select {
			case c <- &data[V]{data: v, err: e}:
			}
			close(c)
		}
		this.syncResult = []chan *data[V](nil)
		this.mu.Unlock()
		this.syncDone <- struct{}{}
	}()

	c := make(chan *data[V], 1)
	this.async(func(v V, e error) {
		select {
		case c <- &data[V]{data: v, err: e}:
		default:
		}
	}, timeout, 1)

	select {
	case result := <-c:
		return result.data, result.err
	case <-time.After(timeout):
		var zero V
		return zero, errors.New("超时")
	}
}

func (this *async[V]) async(f Handler[V], timeout time.Duration, num int) {
	this.mu.Lock()
	defer this.mu.Unlock()
	this.list = append(this.list, &asyncItem[V]{f: f, timeout: timeout, start: time.Now(), number: int32(num)})
}

func (this *async[V]) done(v V, errs ...error) {
	this.mu.Lock()
	defer this.mu.Unlock()

	err := conv.Default[error](nil, errs...)
	invalid := map[int]bool{}
	for i, t := range this.list {
		if !t.do(v, err) {
			invalid[i] = true
		}
	}
	if len(invalid) > this.clearNum {
		list := []*asyncItem[V](nil)
		for i, l := range this.list {
			if !invalid[i] {
				list = append(list, l)
			}
		}
		this.list = list
	}
}

type asyncItem[V any] struct {
	start   time.Time
	timeout time.Duration
	number  int32
	current int32
	f       Handler[V]
}

func (this *asyncItem[V]) do(v V, err error) bool {
	if this == nil {
		return false
	}
	if this.timeout > 0 && time.Since(this.start) > this.timeout {
		return false
	}
	if this.number < 0 || this.current < this.number {
		current := atomic.AddInt32(&this.current, 1)
		if this.number < 0 || current <= this.number {
			if this.f != nil {
				this.f(v, err)
			}
		}
	}
	return true
}
