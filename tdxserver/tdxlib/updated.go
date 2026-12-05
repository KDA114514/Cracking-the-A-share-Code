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
	err := up.Update()
	if err != nil {
		return err
	}
	cr := cron.New(cron.WithSeconds())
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

func (u *Updated) Update(key string) error {
	_, err := u.db.Exec("UPDATE `update` SET `Time`=? WHERE `Key`=?", time.Now().Unix(), key)
	return err
}

func (u *Updated) Updated(key string) (bool, error) {
	var updateTimeUnix int64
	err := u.db.QueryRow("SELECT `Time` FROM `update` WHERE `Key`=?", key).Scan(&updateTimeUnix)
	if err == sql.ErrNoRows {
		if _, err = u.db.Exec("INSERT INTO `update` (`Key`, `Time`) VALUES (?, ?)", key, time.Now().Unix()); err != nil {
			return true, err
		}
		return false, nil
	} else if err != nil {
		return true, err
	}

	now := time.Now()
	node := time.Date(now.Year(), now.Month(), now.Day(), u.hour, u.minute, 0, 0, time.Local)
	updateTime := time.Unix(updateTimeUnix, 0)
	if now.Sub(node) > 0 {
		if updateTime.Sub(node) < 0 {
			return false, nil
		}
	} else {
		if updateTime.Sub(node.Add(-time.Hour*24)) < 0 {
			return false, nil
		}
	}
	return true, nil
}

type UpdateModel struct {
	Key  string
	Time int64
}

func (*UpdateModel) TableName() string {
	return "update"
}
