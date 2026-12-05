package chans

import (
	"errors"
	"time"
)

type MustWriter chan []byte

func (this MustWriter) Write(p []byte) (int, error) {
	this <- p
	return len(p), nil
}

func (this MustWriter) WriteTimeout(p []byte, timeout time.Duration) (int, error) {
	select {
	case this <- p:
		return len(p), nil
	case <-time.After(timeout):
		return 0, errors.New("写入超时")
	}
}

type TryWriter chan []byte

func (this TryWriter) Write(p []byte) (int, error) {
	select {
	case this <- p:
		return len(p), nil
	default:
		return 0, nil
	}
}
