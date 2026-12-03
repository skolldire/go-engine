// Command example demonstrates native handles with a nonconnecting stdlib connector.
package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"github.com/skolldire/go-engine/database/atomic"
)

type connector struct{}

func (connector) Connect(context.Context) (driver.Conn, error) {
	return nil, errors.New("example has no transport")
}
func (connector) Driver() driver.Driver { return nativeDriver{} }

type nativeDriver struct{}

func (nativeDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("example has no transport")
}
func main() {
	cfg := atomic.DefaultConfig()
	if e := cfg.Validate(); e != nil {
		panic(e)
	}
	db := sql.OpenDB(connector{})
	defer func() { _ = db.Close() }()
	p, e := atomic.Borrow(db)
	if e != nil {
		panic(e)
	}
	if p.DB() != db || p.DBTX() != db {
		panic("native handle changed")
	}
	if e = p.Close(); e != nil {
		panic(e)
	}
	_ = p.Stats()
	fmt.Println("atomic borrowed native pool; no server claimed")
}
