// 通达信板块文件协议封装 — 行业/概念/风格板块成分股、个股行业归属
//
// 数据源: 通达信网络数据源（端口 7709，复用主连接池）
// 无需启动浏览器，零 CDP 依赖
package tdxsource

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"log"

	inx "github.com/stock-analysis/tdxlib"
	"github.com/stock-analysis/tdxlib/protocol"
)

// ---------------------------- 数据类型 ----------------------------

// BlockItem 板块及其成分股
type BlockItem struct {
	Name  string   `json:"name"`  // 板块名称
	Index string   `json:"index"` // 板块指数代码(id)，如 880xxx
	Type  uint16   `json:"type"`  // 板块类型
	Codes []string `json:"codes"` // 成分股代码(7位, 首字符市场标志: 1=沪 0=深)
}

// TdxHyItem 个股行业归属（来自 tdxhy.cfg）
type TdxHyItem struct {
	Market uint8  `json:"market"` // 0=深 1=沪
	Code   string `json:"code"`   // 6位代码
	TdxHy  string `json:"tdx_hy"` // 通达信行业代码
	SwHy   string `json:"sw_hy"`  // 申万行业代码
}

// TdxBkItem 概念板块简称↔全称映射
type TdxBkItem struct {
	Short string `json:"short"`
	Full  string `json:"full"`
}

// TdxZsItem 板块指数定义
type TdxZsItem struct {
	Name    string `json:"name"`
	Code    string `json:"code"` // 板块指数代码 880xxx
	Type    uint16 `json:"type"`
	SubType uint16 `json:"sub_type"`
	Ref     string `json:"ref"`
}

// ---------------------------- 底层下载 ----------------------------

// downloadBlockFile 通过块协议下载完整文件
func downloadBlockFile(filename string) ([]byte, error) {
	p, err := GetPool()
	if err != nil {
		return nil, err
	}
	var data []byte
	err = p.Do(func(c *inx.Client) error {
		// 1. 获取文件大小
		resp, e := c.SendFrame(protocol.MBlock.FrameMeta(filename))
		if e != nil {
			return fmt.Errorf("获取 %s 元信息失败: %w", filename, e)
		}
		meta, ok := resp.(*protocol.BlockMetaResp)
		if !ok {
			return fmt.Errorf("%s 元信息类型异常", filename)
		}
		if meta.Size == 0 {
			return fmt.Errorf("%s 文件大小为0", filename)
		}

		// 2. 分块下载
		const chunkSize uint32 = 0x7530 // 30000
		var offset uint32
		for offset < meta.Size {
			size := chunkSize
			if meta.Size-offset < chunkSize {
				size = meta.Size - offset
			}
			resp, e := c.SendFrame(protocol.MBlock.FrameInfo(offset, size, filename))
			if e != nil {
				return fmt.Errorf("%s 分块下载失败 offset=%d: %w", filename, offset, e)
			}
			chunk, ok := resp.(*protocol.BlockInfoResp)
			if !ok {
				return fmt.Errorf("%s 分块类型异常 offset=%d", filename, offset)
			}
			data = append(data, chunk.Data...)
			offset += size
		}
		return nil
	})
	return data, err
}

// downloadZHB 下载并解压 zhb.zip 总包，返回文件名→内容的映射
func downloadZHB() (map[string][]byte, error) {
	raw, err := downloadBlockFile(protocol.ReportZHB)
	if err != nil {
		return nil, fmt.Errorf("下载 zhb.zip 失败: %w", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, fmt.Errorf("解压 zhb.zip 失败: %w", err)
	}

	result := make(map[string][]byte, len(zr.File))
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		rc, e := f.Open()
		if e != nil {
			continue
		}
		content, e := io.ReadAll(rc)
		rc.Close()
		if e != nil {
			continue
		}
		result[f.Name] = content
	}
	log.Printf("[Block] zhb.zip 解压完成: %d 个文件", len(result))
	return result, nil
}

// ---------------------------- 板块文件解析 ----------------------------

// GetIndustryBlocks 获取行业板块成分股（从 TDX 网络直接拉取）
func GetIndustryBlocks() ([]BlockItem, error) {
	data, err := downloadBlockFile(protocol.BlockFileHY)
	if err != nil {
		return nil, err
	}
	blocks := protocol.ParseBlockFile(data)

	// 尝试下载 tdxzs.cfg 回填板块指数代码
	if zhb, e := downloadZHB(); e == nil {
		if zsData, ok := zhb[protocol.FileTdxZs]; ok {
			zs := protocol.ParseTdxZs(zsData)
			n := protocol.FillBlockIndex(blocks, zs)
			log.Printf("[Block] 行业板块: %d 个, 回填指数代码 %d 个", len(blocks), n)
		}
	}

	return toBlockItems(blocks), nil
}

// GetConceptBlocks 获取概念板块成分股（从 TDX 网络直接拉取）
func GetConceptBlocks() ([]BlockItem, error) {
	data, err := downloadBlockFile(protocol.BlockFileGN)
	if err != nil {
		return nil, err
	}
	blocks := protocol.ParseBlockFile(data)

	// 尝试回填板块指数代码
	if zhb, e := downloadZHB(); e == nil {
		zsData, hasZs := zhb[protocol.FileTdxZs]
		bkData, hasBk := zhb[protocol.FileTdxBk]
		if hasZs {
			zs := protocol.ParseTdxZs(zsData)
			if hasBk {
				bk := protocol.ParseTdxBk(bkData)
				n := protocol.FillBlockIndexAlias(blocks, zs, bk)
				log.Printf("[Block] 概念板块: %d 个, 回填指数代码 %d 个(含别名)", len(blocks), n)
			} else {
				n := protocol.FillBlockIndex(blocks, zs)
				log.Printf("[Block] 概念板块: %d 个, 回填指数代码 %d 个", len(blocks), n)
			}
		}
	}

	return toBlockItems(blocks), nil
}

// StyleBlockName 指数成分股（风格板块）名称 → 布尔列名映射
// FG 板块文件中包含沪深300、上证50、中证500等指数成分股
var StyleBlockNameMap = map[string]string{
	"沪深300":  "hs300",
	"上证50":   "sz50",
	"中证500":  "zz500",
	"创业板指":   "cyb",
	"创业板50":  "cyb", // 归入创业板
	"科创50":   "kc50",
	"中证1000": "zz1000",
}

// GetStyleBlocks 获取指数板块（ZS）成分股 — 含沪深300/上证50等指数成分股
// 使用 GetBlockDataWithIndex 自动完成板块名→指数代码(id)桥接
func GetStyleBlocks() ([]BlockItem, error) {
	return getBlocksWithIndex(protocol.BlockFileZS, "ZS指数板块")
}

// getBlocksWithIndex 通用：下载板块文件+名称桥接
func getBlocksWithIndex(filename, logName string) ([]BlockItem, error) {
	p, err := GetPool()
	if err != nil {
		return nil, err
	}
	var blocks []*protocol.Block
	err = p.Do(func(c *inx.Client) error {
		b, e := c.GetBlockDataWithIndex(filename)
		if e != nil {
			return e
		}
		blocks = b
		return nil
	})
	if err != nil {
		return nil, err
	}
	items := toBlockItems(blocks)

	// 记录含数据的板块数
	nonZero := 0
	for _, b := range items {
		if len(b.Codes) > 0 {
			nonZero++
		}
	}
	log.Printf("[Block] %s: %d 个(有效%d), 共%d条成分股", logName, len(items), nonZero, flattenCodes(items))
	return items, nil
}

func flattenCodes(items []BlockItem) int {
	n := 0
	for _, b := range items {
		n += len(b.Codes)
	}
	return n
}

// GetRegionBlocks 获取地域/风格板块（FG）成分股 — 融资融券/专精特新等风格板块
func GetRegionBlocks() ([]BlockItem, error) {
	return getBlocksWithIndex(protocol.BlockFileFG, "FG风格板块")
}

// toBlockItems 转换 protocol.Block 为 BlockItem
func toBlockItems(src []*protocol.Block) []BlockItem {
	items := make([]BlockItem, len(src))
	for i, b := range src {
		items[i] = BlockItem{
			Name:  b.Name,
			Index: b.Index,
			Type:  b.Type,
			Codes: b.Codes,
		}
	}
	return items
}

// GetTdxHy 获取个股行业归属（tdxhy.cfg）
func GetTdxHy() ([]TdxHyItem, error) {
	data, err := downloadBlockFile(protocol.FileTdxHy)
	if err != nil {
		return nil, err
	}
	hyList := protocol.ParseTdxHy(data)
	items := make([]TdxHyItem, len(hyList))
	for i, h := range hyList {
		items[i] = TdxHyItem{
			Market: h.Market,
			Code:   h.Code,
			TdxHy:  h.TdxHy,
			SwHy:   h.SwHy,
		}
	}
	return items, nil
}

// GetTdxZs 获取板块指数配置（tdxzs.cfg）
func GetTdxZs() ([]TdxZsItem, error) {
	zhb, err := downloadZHB()
	if err != nil {
		return nil, err
	}
	zsData, ok := zhb[protocol.FileTdxZs]
	if !ok {
		return nil, fmt.Errorf("zhb.zip 中未找到 %s", protocol.FileTdxZs)
	}
	zsList := protocol.ParseTdxZs(zsData)
	items := make([]TdxZsItem, len(zsList))
	for i, z := range zsList {
		items[i] = TdxZsItem{
			Name:    z.Name,
			Code:    z.Code,
			Type:    z.Type,
			SubType: z.SubType,
			Ref:     z.Ref,
		}
	}
	return items, nil
}

// GetTdxBk 获取概念板块简称↔全称映射（tdxbk.cfg）
func GetTdxBk() ([]TdxBkItem, error) {
	zhb, err := downloadZHB()
	if err != nil {
		return nil, err
	}
	bkData, ok := zhb[protocol.FileTdxBk]
	if !ok {
		return nil, fmt.Errorf("zhb.zip 中未找到 %s", protocol.FileTdxBk)
	}
	bkList := protocol.ParseTdxBk(bkData)
	items := make([]TdxBkItem, len(bkList))
	for i, b := range bkList {
		items[i] = TdxBkItem{Short: b.Short, Full: b.Full}
	}
	return items, nil
}
