package chans

import "sync"

func NewOrder() *Order {
	return &Order{}
}

type Order struct {
	node []*OrderNode
	mu   sync.Mutex
}

func (this *Order) New() *OrderNode {
	this.mu.Lock()
	defer this.mu.Unlock()
	node := &OrderNode{
		sign: make(chan struct{}, 1),
	}
	if len(this.node) > 0 {
		this.node[len(this.node)-1].next = node
	} else {
		node.sign <- struct{}{}
	}
	this.node = append(this.node, node)
	node.next = this.node[0]
	return node
}

type OrderNode struct {
	sign chan struct{}
	next *OrderNode
}

func (this *OrderNode) Do(fn func()) {
	<-this.sign
	fn()
	this.next.sign <- struct{}{}
}
