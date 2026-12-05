package safe

import (
	"context"
	"sync/atomic"
)

func NewGoroute() *Goroute {
	return NewGorouteWithContext(context.Background())
}

func NewGorouteWithContext(ctx context.Context) *Goroute {
	ctx, cancel := context.WithCancel(ctx)
	return &Goroute{
		ctx:    ctx,
		cancel: cancel,
	}
}

type Goroute struct {
	total  uint64
	active int32
	done   chan struct{}
	ctx    context.Context
	cancel context.CancelFunc
}

func (this *Goroute) Go(fs ...func(ctx context.Context)) {
	for _, f := range fs {
		atomic.AddUint64(&this.total, 1)
		if atomic.AddInt32(&this.active, 1) == 1 {
			this.done = make(chan struct{})
		}
		go func(f func(ctx context.Context)) {
			defer func() {
				recover()
				if atomic.AddInt32(&this.active, -1) == 0 {
					close(this.done)
				}
			}()
			f(this.ctx)
		}(f)
	}
}

func (this *Goroute) Done() <-chan struct{} {
	return this.done
}

func (this *Goroute) Wait() {
	<-this.Done()
}

func (this *Goroute) Active() int {
	return int(atomic.LoadInt32(&this.active))
}

func (this *Goroute) Total() uint64 {
	return atomic.LoadUint64(&this.total)
}

func (this *Goroute) Stop(wait ...bool) {
	this.cancel()
	if len(wait) > 0 && wait[0] {
		this.Done()
	}
}
