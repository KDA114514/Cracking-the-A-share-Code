package coding

type ASCII struct{}

func (this ASCII) Decode(s string) ([]byte, error) {
	return []byte(s), nil
}

func (this ASCII) Encode(bs []byte) string {
	return string(bs)
}

func DecodeASCII(s string) ([]byte, error) {
	return []byte(s), nil
}

func EncodeASCII(bs []byte) string {
	return string(bs)
}
