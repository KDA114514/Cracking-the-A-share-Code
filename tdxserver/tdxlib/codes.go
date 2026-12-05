// 股票代码管理 — ICodes 接口提供 Iter/Get 查询，支持 MySQL/SQLite 持久化与客户端拉取。
package tdx

import (
	"database/sql"
	"errors"
	"iter"
	"math"
	"path/filepath"
	"sync"
	"time"

	"github.com/injoyai/conv"
	"github.com/stock-analysis/tdxlib/lib/db"
	"github.com/stock-analysis/tdxlib/protocol"
)

type (
	CodesOption func(*Codes)

	DialCodesFunc func(c *Client) (ICodes, error)
)

// DefaultCodesSpec 代码表定时刷新 spec（cron 秒级：每天 01:09）
const DefaultCodesSpec = "0 1 9 * * *"

type ICodes interface {
	Iter() iter.Seq2[string, *CodeModel]
	Get(code string) *CodeModel
	GetName(code string) string
	GetStocks(limit ...int) CodeModels
	GetStockCodes(limit ...int) []string
	GetETFs(limit ...int) CodeModels
	GetETFCodes(limit ...int) []string
	GetIndexes(limit ...int) CodeModels
	GetIndexCodes(limit ...int) []string
}

// DefaultCodes 增加单例,部分数据需要通过Codes里面的信息计算
var DefaultCodes ICodes

func WithCodesDB(d *db.DB) CodesOption {
	return func(c *Codes) {
		c.db = d
	}
}

func WithCodesDialDB(dial DialDBFunc) CodesOption {
	return func(c *Codes) {
		c.dialDB = dial
	}
}

func WithCodesSpec(spec string) CodesOption {
	return func(c *Codes) {
		c.spec = spec
	}
}

func WithCodesRetry(retry int) CodesOption {
	return func(c *Codes) {
		c.retry = retry
	}
}

func WithCodesClient(c *Client) CodesOption {
	return func(cs *Codes) {
		cs.c = c
	}
}

func WithCodesDialClient(dial DialClientFunc) CodesOption {
	return func(c *Codes) {
		c.dialClient = dial
	}
}

func WithCodesOption(op ...CodesOption) CodesOption {
	return func(c *Codes) {
		for _, v := range op {
			if v != nil {
				v(c)
			}
		}
	}
}

func NewCodesMysql(dsn string, op ...CodesOption) (*Codes, error) {
	return NewCodes(
		WithCodesDialDB(func() (*db.DB, error) {
			return db.NewMysql(dsn)
		}),
		WithCodesOption(op...),
	)
}

func NewCodesSqlite(op ...CodesOption) (*Codes, error) {
	return NewCodes(op...)
}

// NewCodes 创建股票代码管理器
//
// 建表 SQL（与 xorm 旧版兼容，含索引）：
//   CREATE TABLE IF NOT EXISTS `codes` (`ID` INTEGER PRIMARY KEY AUTOINCREMENT, `Name` TEXT, `Code` TEXT, `Exchange` TEXT, `Multiple` INTEGER, `Decimal` INTEGER, `LastPrice` REAL, `EditDate` INTEGER, `InDate` INTEGER)
//   CREATE INDEX IF NOT EXISTS `idx_codes_code` ON `codes` (`Code`)
//   CREATE INDEX IF NOT EXISTS `idx_codes_exchange` ON `codes` (`Exchange`)
//
// 注意：原 xorm 的 `xorm:"updated"` / `xorm:"created"` 自动时间戳改由 SQL 层手动写入。
func NewCodes(op ...CodesOption) (*Codes, error) {
	cs := &Codes{
		spec:      DefaultCodesSpec,
		retry:     DefaultRetry,
		CodesBase: NewCodesBase(),
		updateKey: "codes",
	}

	WithCodesOption(op...)(cs)

	var err error

	// 初始化连接
	if cs.c == nil {
		if cs.dialClient == nil {
			cs.dialClient = func() (*Client, error) { return DialDefault() }
		}
		cs.c, err = cs.dialClient()
		if err != nil {
			return nil, err
		}
	}

	// 初始化数据库
	if cs.db == nil {
		if cs.dialDB == nil {
			cs.dialDB = func() (*db.DB, error) { return db.NewSqlite(filepath.Join(DefaultDatabaseDir, "codes.db")) }
		}
		cs.db, err = cs.dialDB()
		if err != nil {
			return nil, err
		}
		if _, err = cs.db.Exec("CREATE TABLE IF NOT EXISTS `codes` (`ID` INTEGER PRIMARY KEY AUTOINCREMENT, `Name` TEXT, `Code` TEXT, `Exchange` TEXT, `Multiple` INTEGER, `Decimal` INTEGER, `LastPrice` REAL, `EditDate` INTEGER, `InDate` INTEGER)"); err != nil {
			return nil, err
		}
		// 创建索引（与 xorm 旧版 `xorm:"index"` tag 等价）
		if _, err = cs.db.Exec("CREATE INDEX IF NOT EXISTS `idx_codes_code` ON `codes` (`Code`)"); err != nil {
			return nil, err
		}
		if _, err = cs.db.Exec("CREATE INDEX IF NOT EXISTS `idx_codes_exchange` ON `codes` (`Exchange`)"); err != nil {
			return nil, err
		}
	}
	cs.updated, err = NewUpdated(cs.db, 9, 0)
	if err != nil {
		return nil, err
	}

	// 立即/定时更新
	err = NewTimer(cs.spec, cs.retry, cs)

	return cs, err
}

var _ ICodes = &Codes{}

type Codes struct {
	spec  string //定时规则
	retry int    //重试次数

	dialDB     DialDBFunc
	dialClient DialClientFunc

	/*
		内部字段
	*/

	c         *Client
	db        *db.DB
	updateKey string
	updated   *Updated

	*CodesBase
}

func (c *Codes) Update() error {
	codes, err := c.update()
	if err != nil {
		return err
	}
	c.CodesBase.Update(codes)
	return nil
}

// GetCodes 更新股票并返回结果
func (c *Codes) update() ([]*CodeModel, error) {

	if c.c == nil {
		return nil, errors.New("client is nil")
	}

	//2. 查询数据库所有股票
	rows, err := c.db.Query("SELECT `ID`, `Name`, `Code`, `Exchange`, `Multiple`, `Decimal`, `LastPrice`, `EditDate`, `InDate` FROM `codes`")
	if err != nil {
		return nil, err
	}
	list := []*CodeModel(nil)
	for rows.Next() {
		m := &CodeModel{}
		if err := rows.Scan(&m.ID, &m.Name, &m.Code, &m.Exchange, &m.Multiple, &m.Decimal, &m.LastPrice, &m.EditDate, &m.InDate); err != nil {
			rows.Close()
			return nil, err
		}
		list = append(list, m)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, err
	}

	//如果更新过,则不更新
	updated, err := c.updated.Updated(c.updateKey)
	if err == nil && updated {
		return list, nil
	}

	mCode := make(map[string]*CodeModel, len(list))
	for _, v := range list {
		mCode[v.FullCode()] = v
	}

	//3. 从服务器获取所有股票代码
	insert := []*CodeModel(nil)
	update := []*CodeModel(nil)
	for _, exchange := range []protocol.Exchange{protocol.ExchangeSH, protocol.ExchangeSZ, protocol.ExchangeBJ} {
		resp, err := c.c.GetCodeAll(exchange)
		if err != nil {
			return nil, err
		}
		for _, v := range resp.List {
			code := &CodeModel{
				Name:      v.Name,
				Code:      v.Code,
				Exchange:  exchange.String(),
				Multiple:  v.Multiple,
				Decimal:   v.Decimal,
				LastPrice: v.LastPrice,
			}
			if val, ok := mCode[exchange.String()+v.Code]; ok {
				if val.Name != v.Name {
					update = append(update, code)
				}
				delete(mCode, exchange.String()+v.Code)
			} else {
				insert = append(insert, code)
				list = append(list, code)
			}
		}
	}

	switch c.db.DBType() {
	case "mysql":
		// 1️⃣ 清空
		if _, err := c.db.Exec("TRUNCATE TABLE `codes`"); err != nil {
			return nil, err
		}

		data := append(insert, update...)
		// 2️⃣ 直接批量插入
		batchSize := 3000 // 8000(2m16s) 5000(43s) 3000(11s) 1000(59s)
		for i := 0; i < len(data); i += batchSize {
			end := i + batchSize
			if end > len(data) {
				end = len(data)
			}

			batch := data[i:end]
			err = c.db.Transaction(func(tx *sql.Tx) error {
				stmt, err := tx.Prepare("INSERT INTO `codes` (`Name`, `Code`, `Exchange`, `Multiple`, `Decimal`, `LastPrice`, `EditDate`, `InDate`) VALUES (?, ?, ?, ?, ?, ?, ?, ?)")
				if err != nil {
					return err
				}
				defer stmt.Close()
				now := time.Now().Unix()
				for _, v := range batch {
					if _, err = stmt.Exec(v.Name, v.Code, v.Exchange, v.Multiple, v.Decimal, v.LastPrice, now, now); err != nil {
						return err
					}
				}
				return nil
			})
			if err != nil {
				return nil, err
			}
		}
	default: //"sqlite":
		//4. 插入或者更新数据库
		err = c.db.Transaction(func(tx *sql.Tx) error {
			for _, v := range mCode {
				if _, err = tx.Exec("DELETE FROM `codes` WHERE `Exchange`=? AND `Code`=?", v.Exchange, v.Code); err != nil {
					return err
				}
			}
			now := time.Now().Unix()
			for _, v := range insert {
				if _, err = tx.Exec("INSERT INTO `codes` (`Name`, `Code`, `Exchange`, `Multiple`, `Decimal`, `LastPrice`, `EditDate`, `InDate`) VALUES (?, ?, ?, ?, ?, ?, ?, ?)", v.Name, v.Code, v.Exchange, v.Multiple, v.Decimal, v.LastPrice, now, now); err != nil {
					return err
				}
			}
			for _, v := range update {
				if _, err = tx.Exec("UPDATE `codes` SET `Name`=?, `LastPrice`=?, `EditDate`=? WHERE `Exchange`=? AND `Code`=?", v.Name, v.LastPrice, time.Now().Unix(), v.Exchange, v.Code); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	//更新时间
	err = c.updated.Update(c.updateKey)
	return list, err
}

/*

 */
type CodeModel struct {
	ID        int64   `json:"id"`        //主键
	Name      string  `json:"name"`      //名称,有时候名称会变,例STxxx
	Code      string  `json:"code"`      //代码
	Exchange  string  `json:"exchange"`  //交易所
	Multiple  uint16  `json:"multiple"`  //倍数
	Decimal   int8    `json:"decimal"`   //小数位
	LastPrice float64 `json:"lastPrice"` //昨收价格
	EditDate  int64   `json:"editDate"`  //修改时间
	InDate    int64   `json:"inDate"`    //创建时间
}

func (*CodeModel) TableName() string {
	return "codes"
}

// FullCode 获取完整代码 sz000001
func (c *CodeModel) FullCode() string {
	return c.Exchange + c.Code
}

func (c *CodeModel) Price(p protocol.Price) protocol.Price {
	return protocol.Price(float64(p) * math.Pow10(int(2-c.Decimal)))
}

type CodeModels []*CodeModel

func (c CodeModels) Codes() []string {
	codes := make([]string, len(c))
	for i, v := range c {
		codes[i] = v.FullCode()
	}
	return codes
}

/*

 */
var _ ICodes = &CodesBase{}

func NewCodesBase() *CodesBase {
	c := &CodesBase{}
	c.Update(nil)
	return c
}

type CodesBase struct {
	list []*CodeModel
	m    map[string]*CodeModel
	mu   sync.Mutex
}

func (co *CodesBase) Update(ls []*CodeModel) {
	co.mu.Lock()
	defer co.mu.Unlock()
	co.list = ls
	co.m = make(map[string]*CodeModel)
	for _, v := range ls {
		co.m[v.FullCode()] = v
	}
}

func (co *CodesBase) Iter() iter.Seq2[string, *CodeModel] {
	return func(yield func(string, *CodeModel) bool) {
		for _, v := range co.list {
			if !yield(v.FullCode(), v) {
				return
			}
		}
	}
}

func (co *CodesBase) Get(code string) *CodeModel {
	co.mu.Lock()
	defer co.mu.Unlock()
	return co.m[code]
}

// GetName 获取股票名称
func (co *CodesBase) GetName(code string) string {
	c := co.Get(code)
	if c != nil {
		return c.Name
	}
	return ""
}

// GetStocks 获取股票代码,sh6xxx sz0xx sz30xx
func (co *CodesBase) GetStocks(limits ...int) CodeModels {
	limit := conv.Default(-1, limits...)
	ls := []*CodeModel(nil)
	for _, m := range co.list {
		code := m.FullCode()
		if protocol.IsStock(code) {
			ls = append(ls, m)
		}
		if limit > 0 && len(ls) >= limit {
			break
		}
	}
	return ls
}

// GetStockCodes 获取股票代码,sh6xxx sz0xx sz30xx
func (co *CodesBase) GetStockCodes(limits ...int) []string {
	return co.GetStocks(limits...).Codes()
}

// GetETFs 获取基金代码,sz159xxx,sh510xxx,sh511xxx
func (co *CodesBase) GetETFs(limits ...int) CodeModels {
	limit := conv.Default(-1, limits...)
	ls := []*CodeModel(nil)
	for _, m := range co.list {
		code := m.FullCode()
		if protocol.IsETF(code) {
			ls = append(ls, m)
		}
		if limit > 0 && len(ls) >= limit {
			break
		}
	}
	return ls
}

// GetETFCodes 获取基金代码,sz159xxx,sh510xxx,sh511xxx
func (co *CodesBase) GetETFCodes(limits ...int) []string {
	return co.GetETFs(limits...).Codes()
}

// GetIndexes 获取基金代码,sz159xxx,sh510xxx,sh511xxx
func (co *CodesBase) GetIndexes(limits ...int) CodeModels {
	limit := conv.Default(-1, limits...)
	ls := []*CodeModel(nil)
	for _, m := range co.list {
		code := m.FullCode()
		if protocol.IsIndex(code) {
			ls = append(ls, m)
		}
		if limit > 0 && len(ls) >= limit {
			break
		}
	}
	return ls
}

// GetIndexCodes 获取基金代码,sz159xxx,sh510xxx,sh511xxx
func (co *CodesBase) GetIndexCodes(limits ...int) []string {
	return co.GetIndexes(limits...).Codes()
}
