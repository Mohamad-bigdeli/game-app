package migrator

import (
	"database/sql"
	"fmt"
	"game-app/data/database"

	_ "github.com/go-sql-driver/mysql"
	migrate "github.com/rubenv/sql-migrate"
)

type Migrator struct {
	dialect    string
	dbConfig   database.MysqlConfig
	migrations *migrate.FileMigrationSource
	conn       *sql.DB
}

func New(dbConfig database.MysqlConfig) Migrator {
	migrations := &migrate.FileMigrationSource{
		Dir: "./data/database/migrations",
	}

	dsn := fmt.Sprintf("%s:%s@(%s:%d)/%s?parseTime=true",
		dbConfig.Username,
		dbConfig.Password,
		dbConfig.Host,
		dbConfig.Port,
		dbConfig.DBName,
	)

	conn, err := sql.Open("mysql", dsn)
	if err != nil {
		panic(fmt.Errorf("can't open mysql connection: %w", err))
	}

	return Migrator{dialect: "mysql", dbConfig: dbConfig, migrations: migrations, conn: conn}
}

func (m *Migrator) Up() {
	n, err := migrate.Exec(m.conn, m.dialect, m.migrations, migrate.Up)
	if err != nil {
		panic(fmt.Errorf("can't execute migrations: %w", err))
	}
	fmt.Printf("migrated %d migrations\n", n)
}

func (m *Migrator) Down() {
	n, err := migrate.Exec(m.conn, m.dialect, m.migrations, migrate.Down)
	if err != nil {
		panic(fmt.Errorf("can't rollback migrations: %w", err))
	}
	fmt.Printf("rollbacked %d migrations\n", n)
}

func (m *Migrator) Status() {
	panic("not implemented")
}
