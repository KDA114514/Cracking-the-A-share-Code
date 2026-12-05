package coding

import "encoding/hex"

type HEX struct{}

func (this HEX) Decode(s string) ([]byte, error) {
	return hex.DecodeString(s)
}

func (this HEX) Encode(bs []byte) string {
	return hex.EncodeToString(bs)
}

func DecodeHEX(s string) ([]byte, error) {
	return hex.DecodeString(s)
}

func EncodeHEX(bs []byte) string {
	return hex.EncodeToString(bs)
}
