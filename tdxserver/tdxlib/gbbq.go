package tdx

import (
	"database/sql"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/stock-analysis/tdxlib/lib/db"
	"github.com/stock-analysis/tdxlib/protocol"
)

type IGbbq interface {
	GetEquity(code string, t time.Time) *protocol.Equity
	GetTurnover(code string, t time.Time, volume int64) float64
	GetXRXDs(code string) protocol.XRXDs
	GetFactors(code string, ks protocol.Klines) []*protocol.Factor
}

type (
	GbbqOption func(e *Gbbq)

	DialGbbqFunc func(c *Client) (IGbbq, error)
)

const DefaultGbbqSpec = "0 5 9 * * *"

func WithGbbqRetry(retry int) GbbqOption {
	return func(s *Gbbq) {
		s.retry = retry
	}
}

func WithGbbqSpec(spec string) GbbqOption {
	return func(s *Gbbq) {
		s.spec = spec
	}
}

func WithGbbqDB(d *db.DB) GbbqOption {
	return func(s *Gbbq) {
		s.db = d
	}
}

func WithGbbqDialDB(dial func() (*db.DB, error)) GbbqOption {
	return func(s *Gbbq) {
		s.dialDB = dial
	}
}

func WithGbbqClient(c *Client) GbbqOption {
	return func(s *Gbbq) {
		s.c = c
	}
}

func WithGbbqDialClient(dial DialClientFunc) GbbqOption {
	return func(s *Gbbq) {
		s.dialClient = dial
	}
}

func WithGbbqOption(op ...GbbqOption) GbbqOption {
	return func(s *Gbbq) {
		for _, o := range op {
			if o != nil {
				o(s)
			}
		}
	}
}

func NewGbbq(op ...GbbqOption) (*Gbbq, error) {
	s := &Gbbq{
		spec:      DefaultGbbqSpec,
		retry:     DefaultRetry,
		updateKey: "gbbq",
		dialDB:    nil,
		m:         make(map[string][]*protocol.Gbbq),
	}

	WithGbbqOption(op...)(s)

	var err error

	if s.c == nil {
		if s.dialClient == nil {
			s.dialClient = func() (*Client, error) { return DialDefault() }
		}
		s.c, err = s.dialClient()
		if err != nil {
			return nil, err
		}
	}

	if s.db == nil {
		if s.dialDB == nil {
			s.dialDB = func() (*db.DB, error) {
				return db.NewSqlite(filepath.Join(DefaultDatabaseDir, "gbbq.db"))
			}
		}
		s.db, err = s.dialDB()
		if err != nil {
			return nil, err
		}
	}
	if _, err = s.db.Exec("CREATE TABLE IF NOT EXISTS `gbbq` (`Code` TEXT, `Time` DATETIME, `Category` INTEGER, `C1` REAL, `C2` REAL, `C3` REAL, `C4` REAL)"); err != nil {
		return nil, err
	}
	s.updated, err = NewUpdated(s.db, 9, 0)
	if err != nil {
		return nil, err
	}

	err = NewTimer(s.spec, s.retry, s)

	return s, err
}

type Gbbq struct {
	spec       string
	retry      int
	updateKey  string
	dialDB     DialDBFunc
	dialClient DialClientFunc

	c       *Client
	db      *db.DB
	updated *Updated
	m       map[string][]*protocol.Gbbq
	mu      sync.RWMutex
}

func (gb *Gbbq) All() map[string][]*protocol.Gbbq {
	m := make(map[string][]*protocol.Gbbq)
	gb.mu.RLock()
	defer gb.mu.RUnlock()
	for k, v := range gb.m {
		m[k] = v
	}
	return m
}

func (gb *Gbbq) GetEquity(code string, t time.Time) *protocol.Equity {
	code = protocol.AddPrefix(code)
	gb.mu.RLock()
	ls := gb.m[code]
	gb.mu.RUnlock()
	for i := len(ls) - 1; i >= 0; i-- {
		v := ls[i]
		if v.IsEquity() && t.Unix() >= IntegerDay(v.Time).Unix() {
			return v.Equity()
		}
	}
	return nil
}

func (gb *Gbbq) GetXRXDs(code string) protocol.XRXDs {
	code = protocol.AddPrefix(code)
	gb.mu.RLock()
	ls := gb.m[code]
	gb.mu.RUnlock()
	res := protocol.XRXDs{}
	for _, v := range ls {
		if v.IsXRXD() {
			res = append(res, v.XRXD())
		}
	}
	return res
}

func (gb *Gbbq) GetXRXDMap(code string) map[string]*protocol.XRXD {
	code = protocol.AddPrefix(code)
	gb.mu.RLock()
	ls := gb.m[code]
	gb.mu.RUnlock()
	res := map[string]*protocol.XRXD{}
	for _, v := range ls {
		if v.IsXRXD() {
			res[v.Time.Format(time.DateOnly)] = v.XRXD()
		}
	}
	return res
}

func (gb *Gbbq) GetFactors(code string, ks protocol.Klines) []*protocol.Factor {
	return gb.GetXRXDs(code).Pre(ks).Factors()
}

func (gb *Gbbq) QFQ(code string, ks protocol.Klines) protocol.Klines {
	return protocol.ApplyQFQ(ks, gb.GetFactors(code, ks))
}

func (gb *Gbbq) HFQ(code string, ks protocol.Klines) protocol.Klines {
	return protocol.ApplyHFQ(ks, gb.GetFactors(code, ks))
}

func (gb *Gbbq) QFQKlineDay(code string) (protocol.Klines, error) {
	resp, err := gb.c.GetKlineDayAll(code)
	if err != nil {
		return nil, err
	}
	return gb.QFQ(code, resp.List), nil
}

func (gb *Gbbq) HFQKlineDay(code string) (protocol.Klines, error) {
	resp, err := gb.c.GetKlineDayAll(code)
	if err != nil {
		return nil, err
	}
	return gb.HFQ(code, resp.List), nil
}

func (gb *Gbbq) GetTurnover(code string, t time.Time, volume int64) float64 {
	x := gb.GetEquity(code, t)
	if x == nil {
		return 0
	}
	return x.Turnover(volume)
}

func (gb *Gbbq) Update() error {
	old, err := gb.loading()
	if err != nil {
		return err
	}

	gb.sort(old)
	gb.mu.Lock()
	gb.m = old
	gb.mu.Unlock()

	updated, err := gb.updated.Updated(gb.updateKey)
	if err == nil && updated {
		return nil
	}
	_new, err := gb.update()
	if err != nil {
		return err
	}

	gb.sort(_new)
	gb.mu.Lock()
	gb.m = _new
	gb.mu.Unlock()

	return nil
}

func (gb *Gbbq) sort(m map[string][]*protocol.Gbbq) {
	for _, v := range m {
		sort.Slice(v, func(i, j int) bool {
			return v[i].Time.Before(v[j].Time)
		})
	}
}

func (gb *Gbbq) loading() (map[string][]*protocol.Gbbq, error) {
	rows, err := gb.db.Query("SELECT `Code`, `Time`, `Category`, `C1`, `C2`, `C3`, `C4` FROM `gbbq` ORDER BY `Time` ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string][]*protocol.Gbbq{}
	for rows.Next() {
		g := &protocol.Gbbq{}
		if err := rows.Scan(&g.Code, &g.Time, &g.Category, &g.C1, &g.C2, &g.C3, &g.C4); err != nil {
			return nil, err
		}
		m[g.Code] = append(m[g.Code], g)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return m, nil
}

func (gb *Gbbq) update() (map[string][]*protocol.Gbbq, error) {
	gbbqs, err := gb.c.GetGbbqAll()
	if err != nil {
		return nil, err
	}
	err = gb.db.Transaction(func(tx *sql.Tx) error {
		if _, err = tx.Exec("DELETE FROM `gbbq`"); err != nil {
			return err
		}
		stmt, err := tx.Prepare("INSERT INTO `gbbq` (`Code`, `Time`, `Category`, `C1`, `C2`, `C3`, `C4`) VALUES (?, ?, ?, ?, ?, ?, ?)")
		if err != nil {
			return err
		}
		defer stmt.Close()
		for _, ls := range gbbqs {
			for _, v := range ls {
				if _, err = stmt.Exec(v.Code, v.Time, v.Category, v.C1, v.C2, v.C3, v.C4); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	err = gb.updated.Update(gb.updateKey)
	return gbbqs, err
}
