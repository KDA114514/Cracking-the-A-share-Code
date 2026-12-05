package safe

import (
	"context"
	"sync/atomic"

	"github.com/injoyai/conv"
)

func NewRunner2(fn func(ctx context.Context) error) *Runner2 {
	return &Runner2{
		fn:   fn,
		stop: make(chan struct{}),
	}
}

type Runner2 struct {
	running uint32
	fn      func(ctx context.Context) error
	stop    chan struct{}
	cancel  context.CancelFunc
}

func (this *Runner2) SetFunc(fn func(ctx context.Context) error) *Runner2 {
	this.fn = fn
	return this
}

func (this *Runner2) Done() <-chan struct{} {
	return this.stop
}

func (this *Runner2) Running() bool {
	return atomic.LoadUint32(&this.running) == 1
}

func (this *Runner2) Run(ctx ...context.Context) (err error) {

	if atomic.CompareAndSwapUint32(&this.running, 0, 1) {

		defer atomic.StoreUint32(&this.running, 0)

		_ctx := conv.Default(nil, ctx...)
		if _ctx == nil {
			_ctx = context.Background()
		}

		if this.fn != nil {
			defer Recover(&err)
			select {
			case <-this.stop:
				this.stop = make(chan struct{})
			default:
			}
			defer func() { close(this.stop) }()

			ctx2, cancel := context.WithCancel(_ctx)
			defer cancel()
			this.cancel = cancel
			return this.fn(ctx2)
		}
	}

	return
}

func (this *Runner2) Start(ctx context.Context) {
	go this.Run(ctx)
}

func (this *Runner2) Stop(wait ...bool) {
	if this.cancel != nil {
		this.cancel()
		if this.Running() && len(wait) > 0 && wait[0] {
			<-this.Done()
		}
	}
}

func (this *Runner2) Restart(ctx context.Context) {
	this.Stop(true)
	this.Start(ctx)
}
