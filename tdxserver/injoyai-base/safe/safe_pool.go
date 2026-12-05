package safe

func NewPool[T any](max int, new func() *T) *Pool[T] {
	return &Pool[T]{
		ch:  make(chan *T, max),
		new: new,
	}
}

type Pool[T any] struct {
	ch  chan *T
	new func() *T
}

func (this *Pool[T]) Get() *T {
	select {
	case buf := <-this.ch:
		return buf
	default:
		return this.new()
	}
}

func (this *Pool[T]) Put(buf *T) {
	if buf == nil {
		return
	}
	select {
	case this.ch <- buf:
	default:
		*buf = *new(T)
	}
}
