package tdx

import (
	"errors"
	"iter"
	"path/filepath"
	"time"

	"github.com/injoyai/base/maps"
	"github.com/injoyai/conv"
	"github.com/injoyai/logs"
	"github.com/stock-analysis/tdxlib/lib/db"
	"github.com/stock-analysis/tdxlib/protocol"
)

type (
	WorkdayOption   func(w *Workday)
	DialWorkdayFunc func(c *Client) (*Workday, error)
)

const DefaultWorkdaySpec = "0 3 9 * * *"

func WithWorkdaySpec(spec string) WorkdayOption {
	return func(w *Workday) {
		w.spec = spec
	}
}

func WithWorkdayRetry(retry int) WorkdayOption {
	return func(w *Workday) {
		w.retry = retry
	}
}

func WithWorkdayDB(d *db.DB) WorkdayOption {
	return func(w *Workday) {
		w.db = d
	}
}

func WithWorkdayDialDB(dial DialDBFunc) WorkdayOption {
	return func(w *Workday) {
		w.dialDB = dial
	}
}

func WithWorkdayClient(c *Client) WorkdayOption {
	return func(w *Workday) {
		w.c = c
	}
}

func WithWorkdayDialClient(dial DialClientFunc) WorkdayOption {
	return func(w *Workday) {
		w.dialClient = dial
	}
}

func WithWorkdayOption(op ...WorkdayOption) WorkdayOption {
	return func(w *Workday) {
		for _, v := range op {
			v(w)
		}
	}
}

func NewWorkdayMysql(dsn string, op ...WorkdayOption) (*Workday, error) {
	return NewWorkday(
		WithWorkdayDialDB(func() (*db.DB, error) { return db.NewMysql(dsn) }),
		WithWorkdayOption(op...),
	)
}

func NewWorkdaySqlite(op ...WorkdayOption) (*Workday, error) {
	return NewWorkday(op...)
}

func NewWorkday(op ...WorkdayOption) (*Workday, error) {

	w := &Workday{
		spec:       DefaultWorkdaySpec,
		retry:      DefaultRetry,
		dialDB:     nil,
		dialClient: nil,

		c:     nil,
		db:    nil,
		cache: maps.NewBit(),
	}

	for _, v := range op {
		v(w)
	}

	var err error
	if w.db == nil {
		if w.dialDB == nil {
			w.dialDB = func() (*db.DB, error) {
				return db.NewSqlite(filepath.Join(DefaultDatabaseDir, "workday.db"))
			}
		}
		w.db, err = w.dialDB()
		if err != nil {
			return nil, err
		}
	}
	if _, err = w.db.Exec("CREATE TABLE IF NOT EXISTS `workday` (`ID` INTEGER PRIMARY KEY AUTOINCREMENT, `Unix` INTEGER, `Date` TEXT)"); err != nil {
		return nil, err
	}

	if w.c == nil {
		if w.dialClient == nil {
			w.dialClient = func() (*Client, error) { return DialDefault() }
		}
		w.c, err = w.dialClient()
		if err != nil {
			return nil, err
		}
	}

	err = NewTimer(w.spec, w.retry, w)

	return w, err
}

type Workday struct {
	spec       string
	retry      int
	dialDB     DialDBFunc
	dialClient DialClientFunc

	c     *Client
	db    *db.DB
	cache maps.Bit
}

func (w *Workday) Update() error {

	if w.c == nil {
		return errors.New("client is nil")
	}

	rows, err := w.db.Query("SELECT `Unix` FROM `workday` ORDER BY `Unix` ASC")
	if err != nil {
		return err
	}
	var lastUnix int64
	for rows.Next() {
		var u int64
		if err = rows.Scan(&u); err != nil {
			rows.Close()
			return err
		}
		w.cache.Set(uint64(u), true)
		lastUnix = u
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return err
	}

	now := time.Now()
	if lastUnix < IntegerDay(now).Unix() {
		resp, err := w.c.GetIndexDayAll("sh000001")
		if err != nil {
			logs.Err(err)
			return err
		}

		for _, v := range resp.List {
			if unix := v.Time.Unix(); unix > lastUnix {
				if _, err = w.db.Exec("INSERT INTO `workday` (`Unix`, `Date`) VALUES (?, ?)", unix, v.Time.Format("20060102")); err != nil {
					return err
				}
				w.cache.Set(uint64(unix), true)
			}
		}
	}

	return nil
}

func (w *Workday) Is(t time.Time) bool {
	return w.cache.Get(uint64(IntegerDay(t).Add(time.Hour * 15).Unix()))
}

func (w *Workday) TodayIs() bool {
	return w.Is(time.Now())
}

func (w *Workday) RangeYear(year int, f func(t time.Time) bool) {
	w.Range(
		time.Date(year, 1, 1, 0, 0, 0, 0, time.Local),
		time.Date(year, 12, 31, 0, 0, 0, 1, time.Local),
		f,
	)
}

func (w *Workday) Range(start, end time.Time, f func(t time.Time) bool) {
	start = conv.Select(start.Before(protocol.ExchangeEstablish), protocol.ExchangeEstablish, start)
	for ; start.Before(end); start = start.Add(time.Hour * 24) {
		if w.Is(start) {
			if !f(start) {
				return
			}
		}
	}
}

func (w *Workday) IterYear(year int, desc ...bool) iter.Seq[time.Time] {
	return w.Iter(
		time.Date(year, 1, 1, 0, 0, 0, 0, time.Local),
		time.Date(year, 12, 31, 0, 0, 0, 1, time.Local),
		desc...,
	)
}

func (w *Workday) Iter(start, end time.Time, desc ...bool) iter.Seq[time.Time] {
	start = conv.Select(start.Before(protocol.ExchangeEstablish), protocol.ExchangeEstablish, start)
	if len(desc) > 0 && desc[0] {
		return func(yield func(time.Time) bool) {
			for ; end.After(start); end = end.Add(-time.Hour * 24) {
				if w.Is(end) {
					if !yield(end) {
						return
					}
				}
			}
		}
	}
	return func(yield func(time.Time) bool) {
		for ; start.Before(end); start = start.Add(time.Hour * 24) {
			if w.Is(start) {
				if !yield(start) {
					return
				}
			}
		}
	}
}

type WorkdayModel struct {
	ID   int64  `json:"id"`
	Unix int64  `json:"unix"`
	Date string `json:"date"`
}

func (w *WorkdayModel) TableName() string {
	return "workday"
}

func IntegerDay(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, t.Location())
}
