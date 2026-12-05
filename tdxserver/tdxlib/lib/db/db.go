package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"time"

	_ "github.com/glebarez/go-sqlite"
	_ "github.com/go-sql-driver/mysql"
)

type DB struct {
	*sql.DB
	dbType string
}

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

func NewMysql(dsn string) (*DB, error) {
	d, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	return &DB{DB: d, dbType: "mysql"}, nil
}

func (d *DB) DBType() string {
	return d.dbType
}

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

func (d *DB) SetConnMaxLifetime(t time.Duration) *DB {
	d.DB.SetConnMaxLifetime(t)
	return d
}

func (d *DB) SetMaxIdleConns(n int) *DB {
	d.DB.SetMaxIdleConns(n)
	return d
}

func (d *DB) SetMaxOpenConns(n int) *DB {
	d.DB.SetMaxOpenConns(n)
	return d
}
