package safe

import (
	"errors"
	"sync/atomic"
)

func NewCloserErr(err error) *Closer {
	c := &Closer{
		closed: 1,
		err:    err,
		done:   make(chan struct{}),
	}
	close(c.done)
	return c
}

func NewCloser() *Closer {
	return &Closer{
		done: make(chan struct{}),
	}
}

type Closer struct {
	closed    uint32
	err       error
	closeFunc func(err error) error
	done      chan struct{}
}

func (this *Closer) Reset() {
	this.err = nil
	this.done = make(chan struct{})
	atomic.StoreUint32(&this.closed, 0)
}

func (this *Closer) Done() <-chan struct{} {
	return this.done
}

func (this *Closer) Err() error {
	return this.err
}

func (this *Closer) Closed() bool {
	if this == nil {
		return true
	}
	return this.Err() != nil
}

func (this *Closer) Close() error {
	return this.CloseWithErr(errors.New("主动关闭"))
}

func (this *Closer) CloseWithErr(err error) error {
	if err != nil {
		if atomic.CompareAndSwapUint32(&this.closed, 0, 1) {
			this.err = err
			close(this.done)
			if this.closeFunc != nil {
				return this.closeFunc(err)
			}
			return nil
		}
	}
	return nil
}

func (this *Closer) SetCloseFunc(fn func(err error) error) *Closer {
	this.closeFunc = fn
	return this
}
