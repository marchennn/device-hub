package database

import (
	"context"
	"device_hub_service/util/logger"
	"fmt"
	"log/slog"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DBCreds struct {
	url  string
	Pool *pgxpool.Pool
	log  *slog.Logger
}

var (
	onceDBCreds sync.Once
	dbCreds     *DBCreds
	dbCredsUrl  string
)

func (db *DBCreds) Connect() {
	db.log.Info("connect to db")
	if db.Pool == nil {
		conn, err := pgxpool.New(context.Background(), db.url)
		if err != nil {
			panic(fmt.Sprintf("error pgx connection : %s", err))
		}
		db.Pool = conn
	}
}

func (db *DBCreds) Close() {
	db.log.Info(fmt.Sprintf("Close DB with url : %s", db.url))
	if db.Pool != nil {
		db.Pool.Close()
		db.Pool = nil
	}
}

func SetDBCredsURL(url string) {
	dbCredsUrl = url
}

func GetDBCreds() *DBCreds {
	if dbCredsUrl == "" {
		panic("Database Creds URL not setted")
	}
	onceDBCreds.Do(func() {
		dbCreds = &DBCreds{
			url: dbCredsUrl,
			log: logger.GetLogger("DB Creds"),
		}
	})
	return dbCreds
}
