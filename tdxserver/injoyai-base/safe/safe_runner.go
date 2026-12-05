package safe

import (
	"context"
	"sync/atomic"
)

func NewRunner(fn func(ctx context.Context) error) *Runner {
	return NewRunnerWithContext(context.Background(), fn)
}

func NewRunnerWithContext(ctx context.Context, fn func(ctx context.Context) error) *Runner {
	return &Runner{
		fn:   fn,
		ctx:  ctx,
		stop: make(chan struct{}),
	}
}

type Runner struct {
	running uint32
	fn      func(ctx context.Context) error
	ctx     context.Context
	cancel  context.CancelFunc
	stop    chan struct{}
}

func (this *Runner) SetFunc(fn func(ctx context.Context) error) *Runner {
	this.fn = fn
	return this
}

func (this *Runner) Done() <-chan struct{} {
	return this.stop
}

func (this *Runner) Running() bool {
	return atomic.LoadUint32(&this.running) == 1
}

func (this *Runner) Run() (err error) {

	if atomic.CompareAndSwapUint32(&this.running, 0, 1) {

		defer atomic.StoreUint32(&this.running, 0)

		if this.fn != nil {
			defer Recover(&err)
			select {
			case <-this.stop:
				this.stop = make(chan struct{})
			default:
			}
			defer func() { close(this.stop) }()

			ctx2, cancel := context.WithCancel(this.ctx)
			defer cancel()
			this.cancel = cancel
			return this.fn(ctx2)
		}
	}

	return
}

func (this *Runner) Start() {
	go this.Run()
}

func (this *Runner) Stop(wait ...bool) {
	if this.cancel != nil {
		this.cancel()
		if this.Running() && len(wait) > 0 && wait[0] {
			<-this.Done()
		}
	}
}

func (this *Runner) Restart() {
	this.Stop(true)
	this.Start()
}
