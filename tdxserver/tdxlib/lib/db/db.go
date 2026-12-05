// Package db 提供轻量的数据库连接管理，替代原 xorms 封装。
//
// 设计原则：
//   - 只负责连接管理、方言判断、事务封装，不提供 ORM 能力
//   - CRUD 由调用方手写 SQL（参考 lhb_loader.go 的风格）
//   - 兼容 xorm 旧表结构（表名/字段名用反引号转义，兼容 sqlite/mysql）
//
// 替代关系：
//   - xorms.NewSqlite  → db.NewSqlite
//   - xorms.NewMysql   → db.NewMysql
//   - xorms.Engine     → db.DB
//   - xorms.SessionFunc → db.Transaction
//   - engine.Dialect().URI().DBType → db.DBType()
package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"time"

	_ "github.com/glebarez/go-sqlite"
	_ "github.com/go-sql-driver/mysql"
)

// DB 包装 *sql.DB，附加方言信息
type DB struct {
	*sql.DB
	dbType string // "sqlite" 或 "mysql"
}

// NewSqlite 打开 sqlite 数据库
//
// sqlite 是文件数据库，写操作会加锁，因此强制单连接（SetMaxOpenConns(1)），
// 避免并发写入时出现 "database is locked" 错误。
func NewSqlite(filename string) (*DB, error) {
	dir, _ := filepath.Split(filename)
	_ = os.MkdirAll(dir, 0777)
	d, err := sql.Open("sqlite", filename)
	if err != nil {
		return nil, err
	}
	d.SetMaxOpenConns(1)
	return &DB{DB: d, dbType: "sqlite"}, nil
}

// NewMysql 打开 mysql 数据库
func NewMysql(dsn string) (*DB, error) {
	d, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	return &DB{DB: d, dbType: "mysql"}, nil
}

// DBType 返回数据库类型（"sqlite" 或 "mysql"）
//
// 替代 xorm 的 engine.Dialect().URI().DBType
func (d *DB) DBType() string {
	return d.dbType
}

// Transaction 执行事务，出错自动回滚
//
// 替代 xorms.Engine.SessionFunc
func (d *DB) Transaction(fn func(tx *sql.Tx) error) error {
	tx, err := d.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// SetConnMaxLifetime 设置连接超时时间（链式调用）
func (d *DB) SetConnMaxLifetime(t time.Duration) *DB {
	d.DB.SetConnMaxLifetime(t)
	return d
}

// SetMaxIdleConns 设置空闲连接数（链式调用）
func (d *DB) SetMaxIdleConns(n int) *DB {
	d.DB.SetMaxIdleConns(n)
	return d
}

// SetMaxOpenConns 设置最大连接数（链式调用）
func (d *DB) SetMaxOpenConns(n int) *DB {
	d.DB.SetMaxOpenConns(n)
	return d
}
