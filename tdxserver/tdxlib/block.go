package tdx

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"

	"github.com/stock-analysis/tdxlib/protocol"
)

func (cl *Client) GetBlockFileRaw(file string) ([]byte, error) {
	mr, err := cl.SendFrame(protocol.MBlock.FrameMeta(file))
	if err != nil {
		return nil, err
	}
	meta, ok := mr.(*protocol.BlockMetaResp)
	if !ok || meta.Size == 0 {
		return nil, fmt.Errorf("板块文件 %s 无数据", file)
	}
	var buf []byte
	start := uint32(0)
	for start < meta.Size {
		n := uint32(0x7530)
		if meta.Size-start < n {
			n = meta.Size - start
		}
		r, err := cl.SendFrame(protocol.MBlock.FrameInfo(start, n, file))
		if err != nil {
			return nil, err
		}
		info, ok := r.(*protocol.BlockInfoResp)
		if !ok || len(info.Data) == 0 {
			break
		}
		buf = append(buf, info.Data...)
		start += uint32(len(info.Data))
	}
	return buf, nil
}

func (cl *Client) GetBlockData(file string) ([]*protocol.Block, error) {
	buf, err := cl.GetBlockFileRaw(file)
	if err != nil {
		return nil, err
	}
	return protocol.ParseBlockFile(buf), nil
}

func (cl *Client) GetReportFile(file string) ([]byte, error) {
	const chunk = uint32(0x7530)
	var buf []byte
	start := uint32(0)
	for {
		r, err := cl.SendFrame(protocol.MBlock.FrameInfo(start, chunk, file))
		if err != nil {
			return nil, err
		}
		info, ok := r.(*protocol.BlockInfoResp)
		if !ok || len(info.Data) == 0 {
			break
		}
		buf = append(buf, info.Data...)
		start += uint32(len(info.Data))
		if uint32(len(info.Data)) < chunk {
			break
		}
	}
	return buf, nil
}

func (cl *Client) GetZHBFiles() (map[string][]byte, error) {
	raw, err := cl.GetReportFile(protocol.ReportZHB)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("%s 无数据", protocol.ReportZHB)
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, fmt.Errorf("解压 %s 失败: %w", protocol.ReportZHB, err)
	}
	out := make(map[string][]byte, len(zr.File))
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		out[f.Name] = b
	}
	return out, nil
}

func (cl *Client) GetTdxZs() ([]*protocol.TdxZs, error) {
	files, err := cl.GetZHBFiles()
	if err != nil {
		return nil, err
	}
	data, ok := files[protocol.FileTdxZs]
	if !ok {
		return nil, fmt.Errorf("%s 中缺少 %s", protocol.ReportZHB, protocol.FileTdxZs)
	}
	return protocol.ParseTdxZs(data), nil
}

func (cl *Client) GetTdxBk() ([]*protocol.TdxBk, error) {
	files, err := cl.GetZHBFiles()
	if err != nil {
		return nil, err
	}
	data, ok := files[protocol.FileTdxBk]
	if !ok {
		return nil, fmt.Errorf("%s 中缺少 %s", protocol.ReportZHB, protocol.FileTdxBk)
	}
	return protocol.ParseTdxBk(data), nil
}

func (cl *Client) GetBlockDataWithIndex(file string) ([]*protocol.Block, error) {
	blocks, err := cl.GetBlockData(file)
	if err != nil {
		return nil, err
	}
	files, err := cl.GetZHBFiles()
	if err != nil {
		return nil, err
	}
	zs := protocol.ParseTdxZs(files[protocol.FileTdxZs])
	bk := protocol.ParseTdxBk(files[protocol.FileTdxBk])
	protocol.FillBlockIndexAlias(blocks, zs, bk)
	return blocks, nil
}

func (cl *Client) GetTdxStat() ([]*protocol.TdxStat, error) {
	files, err := cl.GetZHBFiles()
	if err != nil {
		return nil, err
	}
	data, ok := files[protocol.FileTdxStat]
	if !ok {
		return nil, fmt.Errorf("%s 中缺少 %s", protocol.ReportZHB, protocol.FileTdxStat)
	}
	return protocol.ParseTdxStat(data), nil
}

func (cl *Client) GetTdxStat2() ([]*protocol.TdxStat2, error) {
	files, err := cl.GetZHBFiles()
	if err != nil {
		return nil, err
	}
	data, ok := files[protocol.FileTdxStat2]
	if !ok {
		return nil, fmt.Errorf("%s 中缺少 %s", protocol.ReportZHB, protocol.FileTdxStat2)
	}
	return protocol.ParseTdxStat2(data), nil
}

func (cl *Client) GetXgsg() ([]*protocol.TdxXgsg, error) {
	files, err := cl.GetZHBFiles()
	if err != nil {
		return nil, err
	}
	data, ok := files[protocol.FileXgsg]
	if !ok {
		return nil, fmt.Errorf("%s 中缺少 %s", protocol.ReportZHB, protocol.FileXgsg)
	}
	return protocol.ParseXgsg(data), nil
}

func (cl *Client) GetTdxHy() ([]*protocol.TdxHy, error) {
	buf, err := cl.GetBlockFileRaw(protocol.FileTdxHy)
	if err != nil {
		return nil, err
	}
	return protocol.ParseTdxHy(buf), nil
}
