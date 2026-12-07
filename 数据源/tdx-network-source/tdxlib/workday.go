// 工作日历 — Workday 计算交易日，结合 db 持久化与定时刷新（DialWorkdayFunc）。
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

// DefaultWorkdaySpec 工作日历定时刷新 spec（cron 秒级：每天 03:09）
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

// NewWorkday 创建工作日管理器
//
// 建表 SQL（与 xorm 旧版兼容）：
//   CREATE TABLE IF NOT EXISTS `workday` (`ID` INTEGER PRIMARY KEY AUTOINCREMENT, `Unix` INTEGER, `Date` TEXT)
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

	//设置定时器,每天早上9点更新数据,8点多获取不到今天的数据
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

// Update 更新
func (w *Workday) Update() error {

	if w.c == nil {
		return errors.New("client is nil")
	}

	//获取全部工作日,按时间升序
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

// Is 是否是工作日
func (w *Workday) Is(t time.Time) bool {
	return w.cache.Get(uint64(IntegerDay(t).Add(time.Hour * 15).Unix()))
}

// TodayIs 今天是否是工作日
func (w *Workday) TodayIs() bool {
	return w.Is(time.Now())
}

// RangeYear 遍历一年的所有工作日
func (w *Workday) RangeYear(year int, f func(t time.Time) bool) {
	w.Range(
		time.Date(year, 1, 1, 0, 0, 0, 0, time.Local),
		time.Date(year, 12, 31, 0, 0, 0, 1, time.Local),
		f,
	)
}

// Range 遍历指定范围的工作日,推荐start带上时间15:00,这样当天小于15点不会触发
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

// Iter 遍历指定范围的工作日,推荐start带上时间15:00,这样当天小于15点不会触发
func (w *Workday) Iter(start, end time.Time, desc ...bool) iter.Seq[time.Time] {
	start = conv.Select(start.Before(protocol.ExchangeEstablish), protocol.ExchangeEstablish, start)
	if len(desc) > 0 && desc[0] {
		//倒序遍历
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
	//正序遍历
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

// WorkdayModel 工作日
type WorkdayModel struct {
	ID   int64  `json:"id"`   //主键
	Unix int64  `json:"unix"` //时间戳
	Date string `json:"date"` //日期
}

func (w *WorkdayModel) TableName() string {
	return "workday"
}

func IntegerDay(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, t.Location())
}
