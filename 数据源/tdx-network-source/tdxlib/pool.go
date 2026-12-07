// 连接池 — IPool 接口（Get/Put/Do/Go）与 NewPool 简易实现，复用通达信连接。
package tdx

import (
	"errors"

	"github.com/injoyai/base/safe"
)

type (
	IPool interface {
		Get() (*Client, error)
		Put(c *Client)
		Do(fn func(c *Client) error) error
		Go(fn func(c *Client)) error
	}
	DialPoolFunc = func() (IPool, error)
)

// NewPool 简易版本的连接池
func NewPool(dial func() (*Client, error), number int) (*Pool, error) {
	if number <= 0 {
		number = 1
	}
	ch := make(chan *Client, number)
	p := &Pool{
		ch: ch,
		Closer: safe.NewCloser().SetCloseFunc(func(err error) error {
			close(ch)
			return nil
		}),
	}
	for i := 0; i < number; i++ {
		c, err := dial()
		if err != nil {
			return nil, err
		}
		p.ch <- c
	}
	return p, nil
}

type Pool struct {
	ch chan *Client
	*safe.Closer
}

func (p *Pool) Get() (*Client, error) {
	select {
	case <-p.Done():
		return nil, p.Err()
	case c, ok := <-p.ch:
		if !ok {
			return nil, errors.New("已关闭")
		}
		return c, nil
	}
}

func (p *Pool) Put(c *Client) {
	select {
	case <-p.Done():
		c.Close()
		return
	case p.ch <- c:
	}
}

func (p *Pool) Do(fn func(c *Client) error) error {
	c, err := p.Get()
	if err != nil {
		return err
	}
	defer p.Put(c)
	return fn(c)
}

func (p *Pool) Go(fn func(c *Client)) error {
	c, err := p.Get()
	if err != nil {
		return err
	}
	go func(c *Client) {
		defer p.Put(c)
		fn(c)
	}(c)
	return nil
}
