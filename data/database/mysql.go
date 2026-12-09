package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type MysqlConfig struct {
	Username string `koanf:"username"`
	Password string `koanf:"password"`
	Host     string `koanf:"host"`
	Port     int    `koanf:"port"`
	DBName   string `koanf:"db_name"`
}

type MySQL struct {
	Conn *sql.DB
}

func NewMysqlDB(config MysqlConfig) *MySQL {
	dsn := fmt.Sprintf("%s:%s@(%s:%d)/%s?parseTime=true",
		config.Username,
		config.Password,
		config.Host,
		config.Port,
		config.DBName,
	)

	conn, err := sql.Open("mysql", dsn)
	if err != nil {
		panic(fmt.Errorf("can't open mysql connection: %w", err))
	}

	if err := conn.Ping(); err != nil {
		panic(fmt.Errorf("can't connect to mysql database: %w", err))
	}

	conn.SetConnMaxLifetime(time.Minute * 3)
	conn.SetMaxOpenConns(10)
	conn.SetMaxIdleConns(10)

	return &MySQL{Conn: conn}
}
