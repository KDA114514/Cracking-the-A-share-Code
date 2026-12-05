package safe

import "sync/atomic"

func NewUse() *Use { return &Use{} }

type Use struct {
	used uint32
	OnUse   func()
	OnUnUse func()
}

func (this *Use) Use() bool {
	if !atomic.CompareAndSwapUint32(&this.used, 0, 1) {
		return false
	}
	if this.OnUse != nil {
		this.OnUse()
	}
	return true
}

func (this *Use) UnUse() bool {
	if !atomic.CompareAndSwapUint32(&this.used, 1, 0) {
		return false
	}
	if this.OnUnUse != nil {
		this.OnUnUse()
	}
	return true
}

func (this *Use) Used() bool {
	return atomic.LoadUint32(&this.used) == 1
}
