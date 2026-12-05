package chans

import (
	"context"
	"sync/atomic"
)

type Rerun struct {
	ch      chan context.Context
	fn      func(ctx context.Context)
	enable  *uint32
	running *uint32
	cancel  context.CancelFunc
}

func NewRerun(fn func(ctx context.Context)) *Rerun {
	e := &Rerun{
		ch:      make(chan context.Context),
		fn:      fn,
		enable:  new(uint32),
		running: new(uint32),
	}
	go func() {
		for ctx := range e.ch {
			if e.fn != nil {
				atomic.StoreUint32(e.running, 1)
				e.fn(ctx)
				atomic.StoreUint32(e.running, 0)
			}
		}
	}()
	return e
}

func (this *Rerun) SetHandler(fn func(ctx context.Context)) {
	this.fn = fn
}

func (this *Rerun) Running() bool {
	return atomic.LoadUint32(this.running) == 1
}

func (this *Rerun) Rerun() {
	if atomic.CompareAndSwapUint32(this.enable, 0, 1) {
		ctx, cancel := context.WithCancel(context.Background())
		if this.cancel != nil {
			this.cancel()
		}
		this.cancel = cancel
		this.ch <- ctx
	}
}

func (this *Rerun) Enabled() bool {
	return atomic.LoadUint32(this.enable) == 1
}

func (this *Rerun) Enable(b ...bool) {
	if len(b) > 0 && !b[0] {
		this.Disable()
		return
	}
	this.Rerun()
}

func (this *Rerun) Disable() {
	if atomic.CompareAndSwapUint32(this.enable, 1, 0) {
		if this.cancel != nil {
			this.cancel()
		}
	}
}
