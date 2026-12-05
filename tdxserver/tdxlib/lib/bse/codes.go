package bse

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/injoyai/conv"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	UrlCodes = "https://www.bse.cn/nqhqController/nqhq_en.do?callback=jQuery3710848510589806625_%d"
)

func GetCodes() ([]*Code, error) {
	list := []*Code(nil)
	for page := 0; page < 200; page++ {
		ls, done, err := getCodes(page)
		if err != nil {
			return nil, err
		}

		list = append(list, ls...)
		if done {
			break
		}
		<-time.After(time.Millisecond * 100)
	}
	return list, nil
}

func getCodes(page int) (_ []*Code, last bool, err error) {

	url := fmt.Sprintf(UrlCodes, time.Now().UnixMilli())

	bodyStr := "page=" + conv.String(page) + "&type_en=%5B%22B%22%5D&sortfield=hqcjsl&sorttype=desc&xxfcbj_en=%5B2%5D&zqdm="

	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(bodyStr))
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.39 (KHTML, like Gecko) Chrome/123.0.0.0 Safari/537.36")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, false, err
	}
	defer resp.Body.Close()

	bs, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, false, err
	}

	i := bytes.IndexByte(bs, '(')
	if len(bs) < 1 || len(bs) <= i {
		return nil, false, errors.New("未知错误: " + string(bs))
	}

	bs = bs[i+1 : len(bs)-1]

	ls := []*Codes(nil)
	err = json.Unmarshal(bs, &ls)
	if err != nil {
		return nil, false, err
	}

	if len(ls) == 0 {
		return nil, false, errors.New("未知错误: " + string(bs))
	}

	return ls[0].Data, ls[0].LastPage, nil
}

type Codes struct {
	Data        []*Code `json:"content"`
	TotalNumber int     `json:"totalElements"`
	TotalPage   int     `json:"totalPages"`
	LastPage    bool    `json:"lastPage"`
}

type Code struct {
	Date      string  `json:"hqjsrq"`
	Code      string  `json:"hqzqdm"`
	Name      string  `json:"hqzqjc"`
	LastClose float64 `json:"hqzrsp"`
	Open      float64 `json:"hqjrkp"`
	High      float64 `json:"hqzgcj"`
	Low       float64 `json:"hqzdcj"`
	Last      float64 `json:"hqzjcj"`
	Volume    int     `json:"hqcjsl"`
	Amount    float64 `json:"hqcjje"`
}
