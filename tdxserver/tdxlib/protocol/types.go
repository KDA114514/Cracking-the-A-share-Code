package protocol

type Control uint8

func (c Control) Uint8() uint8 {
	return uint8(c)
}

const (
	Control01 Control = 0x01
)

type Exchange uint8

func (e Exchange) Uint8() uint8 { return uint8(e) }

func (e Exchange) String() string {
	switch e {
	case ExchangeSZ:
		return "sz"
	case ExchangeSH:
		return "sh"
	case ExchangeBJ:
		return "bj"
	default:
		return "unknown"
	}
}

func (e Exchange) Name() string {
	switch e {
	case ExchangeSH:
		return "上海"
	case ExchangeSZ:
		return "深圳"
	case ExchangeBJ:
		return "北京"
	default:
		return "未知"
	}
}

const (
	ExchangeSZ Exchange = iota
	ExchangeSH
	ExchangeBJ
)

const (
	TypeKline5Minute  uint8 = 0
	TypeKline15Minute uint8 = 1
	TypeKline30Minute uint8 = 2
	TypeKline60Minute uint8 = 3
	TypeKlineHour     uint8 = 3
	TypeKlineDay2     uint8 = 4
	TypeKlineWeek     uint8 = 5
	TypeKlineMonth    uint8 = 6
	TypeKlineMinute   uint8 = 7
	TypeKlineMinute2  uint8 = 8
	TypeKlineDay      uint8 = 9
	TypeKlineQuarter  uint8 = 10
	TypeKlineYear     uint8 = 11
)

const (
	KindIndex = "index"
	KindStock = "stock"
)
