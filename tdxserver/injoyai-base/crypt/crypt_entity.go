package crypt

import (
	"crypto/hmac"
	"github.com/injoyai/base/types"
	"hash"
)

type Entity struct {
	hash.Hash
}

func Hmac(h func() hash.Hash, key []byte) *Entity {
	return New(hmac.New(h, key))
}

func New(h hash.Hash) *Entity {
	return &Entity{Hash: h}
}

func (this *Entity) Hmac(key []byte) *Entity {
	this.Hash = hmac.New(func() hash.Hash {
		return this.Hash
	}, key)
	return this
}

func (this *Entity) Encrypt(bs []byte) types.Bytes {
	this.Write(bs)
	return this.Sum(nil)
}

func (this *Entity) EncryptBytes(bs []byte) []byte {
	return this.Encrypt(bs)
}

func (this *Entity) EncryptString(bs []byte) string {
	return this.Encrypt(bs).String()
}

func (this *Entity) EncryptHEX(bs []byte) string {
	return this.Encrypt(bs).HEX()
}

func (this *Entity) EncryptBase64(bs []byte) string {
	return this.Encrypt(bs).Base64()
}

func (this *Entity) EncryptHEXBase64(bs []byte) string {
	return this.Encrypt(bs).HEXBase64()
}
