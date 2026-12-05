// 定时更新器 — Updater 接口与 NewTimer（cron 定时 + 重试），驱动股票代码/工作日/股本变迁等每日刷新。
package tdx

import (
	"database/sql"
	"time"

	"github.com/injoyai/logs"
	"github.com/robfig/cron/v3"
	"github.com/stock-analysis/tdxlib/lib/db"
)

type Updater interface {
	Update() error
}

func NewTimer(spec string, retry int, up Updater) error {
	//立即更新
	err := up.Update()
	if err != nil {
		return err
	}
	cr := cron.New(cron.WithSeconds())
	// 需要每天早上9点更新数据,8点多获取不到今天的数据
	_, err = cr.AddFunc(spec, func() {
		for i := 0; i == 0 || i < retry; i++ {
			if err := up.Update(); err != nil {
				logs.Err(err)
				<-time.After(time.Minute * 5)
			} else {
				break
			}
		}
	})
	if err != nil {
		return err
	}
	cr.Start()
	return nil
}

// NewUpdated 更新 hour=[9|15] minute=0
//
// 创建 update 表（若不存在），表结构与 xorm 旧版兼容：
//   CREATE TABLE `update` (`Key` TEXT, `Time` INTEGER)
func NewUpdated(d *db.DB, hour, minute int) (*Updated, error) {
	_, err := d.Exec(`CREATE TABLE IF NOT EXISTS ` + "`update`" + ` (
	` + "`Key`" + ` TEXT,
	` + "`Time`" + ` INTEGER
)`)
	return &Updated{db: d, hour: hour, minute: minute}, err
}

type Updated struct {
	db     *db.DB
	hour   int
	minute int
}

// Update 更新指定 key 的更新时间为当前时刻
func (u *Updated) Update(key string) error {
	_, err := u.db.Exec("UPDATE `update` SET `Time`=? WHERE `Key`=?", time.Now().Unix(), key)
	return err
}

// Updated 判断指定 key 是否已更新过（在当前节点之后）
//
// 若 key 不存在则插入一条新记录并返回 false（需要更新）。
// 若 key 存在但更新时间早于当前节点，返回 false（需要更新）。
// 若 key 存在且更新时间晚于当前节点，返回 true（已更新）。
func (u *Updated) Updated(key string) (bool, error) {
	var updateTimeUnix int64
	err := u.db.QueryRow("SELECT `Time` FROM `update` WHERE `Key`=?", key).Scan(&updateTimeUnix)
	if err == sql.ErrNoRows {
		// 不存在，插入一条新记录
		if _, err = u.db.Exec("INSERT INTO `update` (`Key`, `Time`) VALUES (?, ?)", key, time.Now().Unix()); err != nil {
			return true, err
		}
		return false, nil
	} else if err != nil {
		return true, err
	}

	// 判断是否更新过,更新过则不更新
	now := time.Now()
	node := time.Date(now.Year(), now.Month(), now.Day(), u.hour, u.minute, 0, 0, time.Local)
	updateTime := time.Unix(updateTimeUnix, 0)
	if now.Sub(node) > 0 {
		//当前时间在9点之后,且更新时间在9点之前,需要更新
		if updateTime.Sub(node) < 0 {
			return false, nil
		}
	} else {
		//当前时间在9点之前,且更新时间在上个节点之前
		if updateTime.Sub(node.Add(-time.Hour*24)) < 0 {
			return false, nil
		}
	}
	return true, nil
}

type UpdateModel struct {
	Key  string
	Time int64 //更新时间
}

func (*UpdateModel) TableName() string {
	return "update"
}
