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


type BlockItem struct {
	Name  string   `json:"name"`
	Index string   `json:"index"`
	Type  uint16   `json:"type"`
	Codes []string `json:"codes"`
}

type TdxHyItem struct {
	Market uint8  `json:"market"`
	Code   string `json:"code"`
	TdxHy  string `json:"tdx_hy"`
	SwHy   string `json:"sw_hy"`
}

type TdxBkItem struct {
	Short string `json:"short"`
	Full  string `json:"full"`
}

type TdxZsItem struct {
	Name    string `json:"name"`
	Code    string `json:"code"`
	Type    uint16 `json:"type"`
	SubType uint16 `json:"sub_type"`
	Ref     string `json:"ref"`
}


func downloadBlockFile(filename string) ([]byte, error) {
	p, err := GetPool()
	if err != nil {
		return nil, err
	}
	var data []byte
	err = p.Do(func(c *inx.Client) error {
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

		const chunkSize uint32 = 0x7530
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


func GetIndustryBlocks() ([]BlockItem, error) {
	data, err := downloadBlockFile(protocol.BlockFileHY)
	if err != nil {
		return nil, err
	}
	blocks := protocol.ParseBlockFile(data)

	if zhb, e := downloadZHB(); e == nil {
		if zsData, ok := zhb[protocol.FileTdxZs]; ok {
			zs := protocol.ParseTdxZs(zsData)
			n := protocol.FillBlockIndex(blocks, zs)
			log.Printf("[Block] 行业板块: %d 个, 回填指数代码 %d 个", len(blocks), n)
		}
	}

	return toBlockItems(blocks), nil
}

func GetConceptBlocks() ([]BlockItem, error) {
	data, err := downloadBlockFile(protocol.BlockFileGN)
	if err != nil {
		return nil, err
	}
	blocks := protocol.ParseBlockFile(data)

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

var StyleBlockNameMap = map[string]string{
	"沪深300":  "hs300",
	"上证50":   "sz50",
	"中证500":  "zz500",
	"创业板指":   "cyb",
	"创业板50":  "cyb",
	"科创50":   "kc50",
	"中证1000": "zz1000",
}

func GetStyleBlocks() ([]BlockItem, error) {
	return getBlocksWithIndex(protocol.BlockFileZS, "ZS指数板块")
}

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

func GetRegionBlocks() ([]BlockItem, error) {
	return getBlocksWithIndex(protocol.BlockFileFG, "FG风格板块")
}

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
