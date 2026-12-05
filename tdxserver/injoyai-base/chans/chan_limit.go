package chans

type Limit struct {
	c chan struct{}
}

func NewLimit(limit int) *Limit {
	return &Limit{
		c: make(chan struct{}, limit),
	}
}

func (this *Limit) Try() bool {
	select {
	case this.c <- struct{}{}:
	default:
		return false
	}
	return true
}

func (this *Limit) Add() {
	this.c <- struct{}{}
}

func (this *Limit) Done() {
	select {
	case <-this.c:
	default:
	}
}
