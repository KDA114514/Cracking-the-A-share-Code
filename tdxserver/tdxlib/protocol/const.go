package protocol

import "time"

const (
	TypeConnect            = 0x000D
	TypeHeart              = 0x0004
	TypeGbbq               = 0x000F
	TypeCount              = 0x044E
	TypeCode               = 0x0450
	TypeQuote              = 0x053E
	TypeMinute             = 0x051D
	TypeCallAuction        = 0x056A
	TypeMinuteTrade        = 0x0FC5
	TypeHistoryMinute      = 0x0FB4
	TypeHistoryMinuteTrade = 0x0FB5
	TypeKline              = 0x052D
)

var (
	ExchangeEstablish = time.Date(1990, 12, 19, 0, 0, 0, 0, time.Local)
)

