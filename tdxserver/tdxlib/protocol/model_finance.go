package protocol

import (
	"encoding/binary"
	"errors"
	"math"
)

const TypeFinance uint16 = 0x0010

type FinanceInfo struct {
	Market   uint8
	Code     string
	LiuTongGuBen   float64
	Province       uint16
	Industry       uint16
	UpdatedDate    uint32
	IPODate        uint32
	ZongGuBen      float64
	GuoJiaGu       float64
	FaQiRenFaRenGu float64
	FaRenGu        float64
	BGu            float64
	HGu            float64
	ZhiGongGu      float64
	ZongZiChan     float64
	LiuDongZiChan  float64
	GuDingZiChan   float64
	WuXingZiChan   float64
	GuDongRenShu   float64
	LiuDongFuZhai  float64
	ChangQiFuZhai  float64
	ZiBenGongJiJin float64
	JingZiChan     float64
	ZhuYingShouRu  float64
	ZhuYingLiRun   float64
	YingShouZhangKuan float64
	YingYeLiRun    float64
	TouZiShouYi    float64
	JingYingXianJinLiu float64
	ZongXianJinLiu float64
	CunHuo         float64
	LiRunZongHe    float64
	ShuiHouLiRun   float64
	JingLiRun      float64
	WeiFenLiRun    float64
	BaoLiu1        float64
	BaoLiu2        float64
}

type finance struct{}

var MFinance finance

func (finance) Frame(market uint8, code string) *Frame {
	data := make([]byte, 9)
	data[0] = 0x01
	data[1] = 0x00
	data[2] = market
	copy(data[3:9], code)
	return &Frame{Control: Control01, Type: TypeFinance, Data: data}
}

func f32(bs []byte) float64 { return float64(math.Float32frombits(binary.LittleEndian.Uint32(bs))) }

func (finance) Decode(bs []byte) (*FinanceInfo, error) {
	if len(bs) < 145 {
		return nil, errors.New("finance 数据长度不足")
	}
	pos := 2
	fi := &FinanceInfo{
		Market: bs[pos],
		Code:   string(bs[pos+1 : pos+7]),
	}
	pos += 7
	const w = 10000.0
	fi.LiuTongGuBen = f32(bs[pos:pos+4]) * w
	fi.Province = binary.LittleEndian.Uint16(bs[pos+4 : pos+6])
	fi.Industry = binary.LittleEndian.Uint16(bs[pos+6 : pos+8])
	fi.UpdatedDate = binary.LittleEndian.Uint32(bs[pos+8 : pos+12])
	fi.IPODate = binary.LittleEndian.Uint32(bs[pos+12 : pos+16])
	pos += 16
	flt := func(i int) float64 { return f32(bs[pos+i*4 : pos+i*4+4]) }
	fi.ZongGuBen = flt(0) * w
	fi.GuoJiaGu = flt(1) * w
	fi.FaQiRenFaRenGu = flt(2) * w
	fi.FaRenGu = flt(3) * w
	fi.BGu = flt(4) * w
	fi.HGu = flt(5) * w
	fi.ZhiGongGu = flt(6) * w
	fi.ZongZiChan = flt(7) * w
	fi.LiuDongZiChan = flt(8) * w
	fi.GuDingZiChan = flt(9) * w
	fi.WuXingZiChan = flt(10) * w
	fi.GuDongRenShu = flt(11)
	fi.LiuDongFuZhai = flt(12) * w
	fi.ChangQiFuZhai = flt(13) * w
	fi.ZiBenGongJiJin = flt(14) * w
	fi.JingZiChan = flt(15) * w
	fi.ZhuYingShouRu = flt(16) * w
	fi.ZhuYingLiRun = flt(17) * w
	fi.YingShouZhangKuan = flt(18) * w
	fi.YingYeLiRun = flt(19) * w
	fi.TouZiShouYi = flt(20) * w
	fi.JingYingXianJinLiu = flt(21) * w
	fi.ZongXianJinLiu = flt(22) * w
	fi.CunHuo = flt(23) * w
	fi.LiRunZongHe = flt(24) * w
	fi.ShuiHouLiRun = flt(25) * w
	fi.JingLiRun = flt(26) * w
	fi.WeiFenLiRun = flt(27) * w
	fi.BaoLiu1 = flt(28)
	fi.BaoLiu2 = flt(29)
	return fi, nil
}
