package types

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"github.com/injoyai/conv"
	"io"
	"math"
	"strconv"
)

type Bs = Bytes

type Bytes []byte

func (this Bytes) Len() int {
	return len(this)
}

func (this Bytes) Cap() int {
	return cap(this)
}

func (this Bytes) Error() string {
	return this.String()
}

func (this Bytes) WriteTo(w io.Writer) (int64, error) {
	n, err := w.Write(this)
	return int64(n), err
}

func (this Bytes) Sum() byte {
	b := byte(0)
	for _, v := range this {
		b += v
	}
	return b
}

func (this Bytes) Copy() Bytes {
	cp := make([]byte, len(this))
	copy(cp, this)
	return cp
}

func (this Bytes) Equal(bs Bytes) bool {
	if (this == nil) != (bs == nil) {
		return false
	}
	return bytes.Equal(this, bs)
}

func (this Bytes) Upper() Bytes {
	return bytes.ToUpper(this)
}

func (this Bytes) Lower() Bytes {
	return bytes.ToLower(this)
}

func (this Bytes) String() string {
	return string(this)
}

func (this Bytes) HEX() string {
	return hex.EncodeToString(this)
}

func (this Bytes) Base64() string {
	return base64.StdEncoding.EncodeToString(this)
}

func (this Bytes) Bytes() []byte {
	return this
}

func (this Bytes) Reader() io.Reader {
	return bytes.NewReader(this.Bytes())
}

func (this Bytes) Buffer() *bytes.Buffer {
	return bytes.NewBuffer(this.Bytes())
}

func (this Bytes) Get(idx int) byte {
	if idx = this.getIdx(idx); idx >= 0 {
		return this[idx]
	}
	return 0
}

func (this Bytes) GetFirst() byte {
	if this.Len() > 0 {
		return this[0]
	}
	return 0
}

func (this Bytes) GetLast() byte {
	if this.Len() > 0 {
		return this[this.Len()-1]
	}
	return 0
}

func (this Bytes) Int16() int16 {
	return int16(this.Uint16())
}

func (this Bytes) Int32() int32 {
	return int32(this.Uint32())
}

func (this Bytes) Int64() int64 {
	return int64(this.Uint64())
}

func (this Bytes) Uint16() uint16 {
	cp := this.Copy()
	for len(cp) < 2 {
		cp = append([]byte{0}, cp...)
	}
	return binary.BigEndian.Uint16(cp)
}

func (this Bytes) Uint32() uint32 {
	cp := this.Copy()
	for len(cp) < 4 {
		cp = append([]byte{0}, cp...)
	}
	return binary.BigEndian.Uint32(cp)
}

func (this Bytes) Uint64() uint64 {
	cp := this.Copy()
	for len(cp) < 8 {
		cp = append([]byte{0}, cp...)
	}
	return binary.BigEndian.Uint64(cp)
}

func (this Bytes) BIN() string {
	return conv.BIN(this)
}

func (this Bytes) Append(b ...byte) Bytes {
	return append(this, b...)
}

func (this Bytes) Reverse() Bytes {
	x := make([]byte, len(this))
	for i, v := range this {
		x[len(this)-i-1] = v
	}
	return x
}

func (this Bytes) Sub(sub byte) Bytes {
	result := make([]byte, len(this))
	for i := range this {
		result[i] = this[i] - sub
	}
	return result
}

func (this Bytes) SubByte(sub byte) Bytes {
	return this.Sub(sub)
}

func (this Bytes) Add(add byte) Bytes {
	result := make([]byte, len(this))
	for i := range this {
		result[i] = this[i] + add
	}
	return result
}

func (this Bytes) AddByte(add byte) Bytes {
	return this.Add(add)
}

func (this Bytes) Endian(order string) Bytes {
	result := []byte(nil)
	sub := 0
	for i := 0; ; i++ {
		for _, v := range order {
			if len(result)+sub == len(this) {
				return result
			}
			switch v {
			case '_':
				sub++
			case '1', '2', '3', '4', '5', '6', '7', '8', '9':
				result = append(result, this.Get(int(v-49)+i*len(order)))
			}
		}
	}
}

func (this Bytes) getIdx(idx int) int {
	length := this.Len()
	if idx < length && idx >= 0 {
		return idx
	}
	if idx < 0 && -idx <= length {
		return length + idx
	}
	return -1
}

func (this Bytes) Split(sep []byte) (result []Bytes) {
	ls := bytes.Split(this, sep)
	for i := range ls {
		result = append(result, ls[i])
	}
	return
}

func (this Bytes) SplitByLength(length int) (result []Bytes) {
	if length == 0 {
		return
	}
	p := this
	for len(this) > length {
		result = append(result, p[:length])
		p = p[length:]
	}
	result = append(result, p)
	return
}


func (this Bytes) HEXBase64() string {
	return Bytes(this.HEX()).Base64()
}

func (this Bytes) ReverseString() string {
	return this.Reverse().String()
}

func (this Bytes) ReverseHEX() string {
	return this.Reverse().HEX()
}

func (this Bytes) ReverseBase64() string {
	return this.Reverse().Base64()
}

func (this Bytes) Sub0x33() Bytes {
	return this.SubByte(0x33)
}

func (this Bytes) Add0x33() Bytes {
	return this.AddByte(0x33)
}

func (this Bytes) StringToInt() (int, error) {
	return strconv.Atoi(this.String())
}

func (this Bytes) StringToFloat64(decimals int) (float64, error) {
	i, err := strconv.Atoi(this.String())
	return float64(i) / math.Pow10(decimals), err
}

func (this Bytes) HEXToInt() (int, error) {
	return strconv.Atoi(this.HEX())
}

func (this Bytes) HEXToFloat64(decimals int) (float64, error) {
	i, err := this.HEXToInt()
	return float64(i) / math.Pow10(decimals), err
}

func (this Bytes) DLT645Int() (int, error) {
	return this.Sub0x33().Reverse().HEXToInt()
}

func (this Bytes) DLT645Float(decimals int) (float64, error) {
	return this.Sub0x33().Reverse().HEXToFloat64(decimals)
}
