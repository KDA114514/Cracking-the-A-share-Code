package types

import (
	"sort"

	"github.com/injoyai/conv"
)

type List[T any] []T

func (this List[T]) Len() int {
	return len(this)
}

func (this List[T]) Cap() int {
	return cap(this)
}

func (this List[T]) Swap(i, j int) {
	this[i], this[j] = this[j], this[i]
}

func (this List[T]) Copy() List[T] {
	ls := make(List[T], len(this))
	copy(ls, this)
	return ls
}

func (this List[T]) getIdx(idx int) int {
	length := this.Len()
	if idx < length && idx >= 0 {
		return idx
	}
	if idx < 0 && -idx <= length {
		return length + idx
	}
	return -1
}

func (this List[T]) Exist(idx int) bool {
	return this.getIdx(idx) >= 0
}

func (this List[T]) Get(idx int) (any, bool) {
	if idx = this.getIdx(idx); idx >= 0 {
		return this[idx], true
	}
	return nil, false
}

func (this List[T]) MustGet(idx int) T {
	if idx = this.getIdx(idx); idx >= 0 {
		return this[idx]
	}
	var zero T
	return zero
}

func (this List[T]) GetVar(idx int) *conv.Var {
	return conv.New(this.MustGet(idx))
}

func (this List[T]) Set(idx int, v T) List[T] {
	if idx = this.getIdx(idx); idx >= 0 {
		this[idx] = v
	}
	return this
}

func (this List[T]) Reverse() List[T] {
	for i := 0; i < this.Len()/2; i++ {
		this.Swap(i, this.Len()-1-i)
	}
	return this
}

func (this List[T]) Sort(fn func(a, b T) bool) List[T] {
	Sort(this, func(i, j int) bool {
		return fn(this[i], this[j])
	})
	return this
}

func (this List[T]) Where(fn func(i int, v T) bool) List[T] {
	cache := make([]T, 0, this.Len())
	for i, v := range this {
		if fn(i, v) {
			cache = append(cache, v)
		}
	}
	return cache
}

func (this List[T]) Del(idx ...int) List[T] {
	m := make(map[int]bool)
	for _, v := range idx {
		if i := this.getIdx(v); i > 0 {
			m[i] = true
		}
	}
	return this.Where(func(i int, v T) bool {
		return !m[i]
	})
}

func (this List[T]) Cut(start int, end ...int) List[T] {
	_end := conv.Default(this.Len(), end...)
	cache := List[T]{}
	if this.Len() > 0 {
		start = this.getIdx(start)
		_end = this.getIdx(_end)
		if _end < 0 {
			_end = len(this)
		}
		if start < 0 {
			start = 0
		}
		if start > _end {
			cache = this[:0]
		} else {
			cache = this[start:_end]
		}
	}
	return cache
}

func (this List[T]) Limit(size int, offset ...int) List[T] {
	start := conv.Default(0, offset...)
	end := start + size
	start = conv.Select(start < 0, 0, start)
	end = conv.Select(end > this.Len(), this.Len(), end)
	end = conv.Select(end < 0, 0, end)
	if start > end {
		return this[:0]
	}
	return this[start:end]
}

func (this List[T]) Split(size int) []List[T] {
	cache := make([]List[T], 0, this.Len()/size)
	for i := 0; i < this.Len(); i += size {
		cache = append(cache, this.Limit(size, i))
	}
	return cache
}

func (this List[T]) Unmarshal(ptr any, p ...conv.UnmarshalParam) error {
	return conv.Unmarshal(this, ptr, p...)
}


func (this List[T]) MergeAlternate(ls ...[]T) List[T] {
	maxLen := this.Len()
	totalLen := this.Len()
	for _, v := range ls {
		_len := len(v)
		totalLen += _len
		if _len > maxLen {
			maxLen = _len
		}
	}
	res := make([]T, 0, totalLen)
	for i := 0; i < maxLen; i++ {
		if i < this.Len() {
			res = append(res, this[i])
		}
		for _, v := range ls {
			if i < len(v) {
				res = append(res, v[i])
			}
		}
	}
	return res
}

func (this List[T]) IsBand(f func(a, b T) bool) bool {
	if this.Len() < 2 {
		return true
	}
	for i := 0; i+1 < this.Len(); i += 2 {
		if !f(this[i], this[i+1]) {
			return false
		}
	}
	for i := 1; i+1 < this.Len(); i += 2 {
		if !f(this[i+1], this[i]) {
			return false
		}
	}
	return true
}

func (this List[T]) IsSort(f func(a, b T) bool) bool {
	if this.Len() < 2 {
		return true
	}
	for i := 0; i+1 < this.Len(); i++ {
		if !f(this[i], this[i+1]) {
			return false
		}
	}
	return true
}


type _sort[T any] struct {
	lessFunc func(i, j int) bool
	Sorter
}

func (this _sort[T]) Less(i, j int) bool {
	return this.lessFunc(i, j)
}

func Sort(s Sorter, fn func(i, j int) bool) {
	sort.Sort(_sort[any]{
		Sorter:   s,
		lessFunc: fn,
	})
}
