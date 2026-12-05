package maps

import (
	"github.com/injoyai/base/chans"
	"github.com/injoyai/base/types"
	"github.com/injoyai/conv"
	"sync"
	"time"
)

type (
	Safe = Generic[any, any]
)

func NewSafe() *Safe {
	return NewGeneric[any, any]()
}

func NewGeneric[K comparable, V any]() *Generic[K, V] {
	e := &Generic[K, V]{
		m: WithMutex[K, *Value[V]](),
	}
	e.ExtendGeneric = conv.NewExtendGeneric[K](e)
	return e
}

type Generic[K comparable, V any] struct {
	m                     types.Mapper[K, *Value[V]]
	hmu                   sync.Map
	clearOnce             sync.Once
	conv.ExtendGeneric[K]

	onGet []func(K, V, bool)
	onSet []func(K, V)
	onDel []func(K)

	subscribe     *chans.Subscribe[K, V]
	subscribeOnce sync.Once
}

func (this *Generic[K, V]) Exist(key K) bool {
	_, has := this.Get(key)
	return has
}

func (this *Generic[K, V]) Has(key K) bool {
	_, has := this.Get(key)
	return has
}

func (this *Generic[K, V]) Get(key K) (V, bool) {
	val, has := this.m.Get(key)
	if has {
		v, exist := val.Val()
		this._onGet(key, v, exist)
		return v, exist
	}
	var zero V
	this._onGet(key, zero, false)
	return zero, false
}

func (this *Generic[K, V]) _onGet(key K, value V, exist bool) {
	for _, f := range this.onGet {
		if f != nil {
			f(key, value, exist)
		}
	}
}

func (this *Generic[K, V]) MustGet(key K) V {
	value, _ := this.Get(key)
	return value
}

func (this *Generic[K, V]) GetVar(key K) *conv.Var {
	val, _ := this.Get(key)
	return conv.New(val)
}

func (this *Generic[K, V]) Set(key K, value V, expiration ...time.Duration) {
	this.m.Set(key, NewValue[V](value, expiration...))
	for _, f := range this.onSet {
		if f != nil {
			f(key, value)
		}
	}
}

func (this *Generic[K, V]) SetExpiration(key K, expiration time.Duration) bool {
	val, has := this.m.Get(key)
	if has {
		val.SetExpiration(expiration)
	}
	return has
}

func (this *Generic[K, V]) Del(key K) {
	this.m.Del(key)
	this.hmu.Delete(key)
	for _, f := range this.onDel {
		if f != nil {
			f(key)
		}
	}
}

func (this *Generic[K, V]) GetAndDel(key K) (V, bool) {
	value, has := this.Get(key)
	if !has {
		return value, has
	}
	this.Del(key)
	return value, has
}

func (this *Generic[K, V]) GetAndSet(key K, value V, expiration ...time.Duration) (V, bool) {
	val, has := this.Get(key)
	this.Set(key, value, expiration...)
	return val, has
}

func (this *Generic[K, V]) GetOrSet(key K, value V, expiration ...time.Duration) (V, bool) {
	val, has := this.Get(key)
	if !has {
		this.Set(key, value, expiration...)
		val = value
	}
	return val, has
}

func (this *Generic[K, V]) GetOrSetByHandler(key K, handler func() (V, error), expiration ...time.Duration) (V, error) {
	val, has := this.Get(key)
	if !has && handler != nil {
		muAny, _ := this.hmu.LoadOrStore(key, &sync.Mutex{})
		mu := muAny.(*sync.Mutex)
		mu.Lock()
		defer mu.Unlock()
		val, has = this.Get(key)
		if !has {
			value, err := handler()
			if err != nil {
				var zero V
				return zero, err
			}
			this.Set(key, value, expiration...)
			val = value
		}
	}
	return val, nil
}

func (this *Generic[K, V]) GetOrSetByHandler2(key K, handler func() V, expiration ...time.Duration) V {
	val, has := this.Get(key)
	if !has && handler != nil {
		muAny, _ := this.hmu.LoadOrStore(key, &sync.Mutex{})
		mu := muAny.(*sync.Mutex)
		mu.Lock()
		defer mu.Unlock()
		val, has = this.Get(key)
		if !has {
			value := handler()
			this.Set(key, value, expiration...)
			val = value
		}
	}
	return val
}

func (this *Generic[K, V]) Range(fn func(key K, value V) bool) {
	this.m.Range(func(key K, value *Value[V]) bool {
		v, _ := value.Val()
		return fn(key, v)
	})
}

func (this *Generic[K, V]) Map() map[K]V {
	m := map[K]V{}
	this.Range(func(key K, value V) bool {
		m[key] = value
		return true
	})
	return m
}

func (this *Generic[K, V]) GMap() map[string]any {
	m := map[string]any{}
	this.Range(func(key K, value V) bool {
		m[conv.String(key)] = value
		return true
	})
	return m
}

func (this *Generic[K, V]) Clone() *Generic[K, V] {
	m := NewGeneric[K, V]()
	this.m.Range(func(key K, value *Value[V]) bool {
		m.m.Set(key, value)
		return true
	})
	return m
}

func (this *Generic[K, V]) Clear() {
	this.m.Range(func(key K, value *Value[V]) bool {
		if !value.Valid() {
			this.m.Del(key)
		}
		return true
	})
}

func (this *Generic[K, V]) RunClear(interval time.Duration) *Generic[K, V] {
	this.clearOnce.Do(func() {
		go func() {
			for {
				<-time.After(interval)
				this.Clear()
			}
		}()
	})
	return this
}


func (this *Generic[K, V]) OnGet(f func(k K, v V, exist bool)) {
	this.onGet = append(this.onGet, f)
}

func (this *Generic[K, V]) OnSet(f func(k K, v V)) {
	this.onSet = append(this.onSet, f)
}

func (this *Generic[K, V]) OnDel(f func(k K)) {
	this.onDel = append(this.onDel, f)
}

func (this *Generic[K, V]) Chan(key K, cap ...int) *chans.Safe[V] {
	return this.Subscribe(key, cap...)
}

func (this *Generic[K, V]) Subscribe(key K, cap ...int) *chans.Safe[V] {
	this.subscribeOnce.Do(func() {
		this.subscribe = chans.NewSubscribe[K, V]()
		this.OnSet(func(k K, v V) {
			this.subscribe.Publish(k, v, 0)
		})
	})
	return this.subscribe.Subscribe(key, cap...)
}
