package datatypes_test

import (
	"log"
	"os"
	"path/filepath"

	"github.com/ormy-go/mysql"
	"github.com/ormy-go/ormy"
	"github.com/ormy-go/ormy/logger"
	"github.com/ormy-go/postgres"
	"github.com/ormy-go/sqlite"
	"github.com/ormy-go/sqlserver"
)

var DB *ormy.DB

func init() {
	var err error
	if DB, err = OpenTestConnection(); err != nil {
		log.Printf("failed to connect database, got error %v\n", err)
		os.Exit(1)
	}
}

func OpenTestConnection() (db *ormy.DB, err error) {
	dbDSN := os.Getenv("GORM_DSN")
	dialect := os.Getenv("GORM_DIALECT")
	switch dialect {
	case "mysql":
		log.Println("testing mysql...")
		if dbDSN == "" {
			dbDSN = "gorm:gorm@tcp(localhost:9910)/gorm?charset=utf8&parseTime=True&loc=UTC"
		}
		db, err = ormy.Open(mysql.Open(dbDSN), &ormy.Config{})
	case "postgres", "postgres_simple":
		log.Printf("testing %v...", dialect)
		if dbDSN == "" {
			dbDSN = "user=gorm password=gorm dbname=gorm port=9920 sslmode=disable TimeZone=Asia/Shanghai"
		}
		if dialect == "postgres" {
			db, err = ormy.Open(postgres.Open(dbDSN), &ormy.Config{})
		} else {
			db, err = ormy.Open(postgres.New(postgres.Config{DSN: dbDSN, PreferSimpleProtocol: true}), &ormy.Config{})
		}
	case "sqlserver":
		// CREATE LOGIN gorm WITH PASSWORD = 'LoremIpsum86';
		// CREATE DATABASE gorm;
		// USE gorm;
		// CREATE USER gorm FROM LOGIN gorm;
		// sp_changedbowner 'gorm';
		log.Println("testing sqlserver...")
		if dbDSN == "" {
			dbDSN = "sqlserver://gorm:LoremIpsum86@localhost:9930?database=gorm"
		}
		db, err = ormy.Open(sqlserver.Open(dbDSN), &ormy.Config{})
	default:
		log.Println("testing sqlite3...")
		db, err = ormy.Open(sqlite.Open(filepath.Join(os.TempDir(), "gorm.db")), &ormy.Config{})
	}

	if debug := os.Getenv("DEBUG"); debug == "true" {
		db.Logger = db.Logger.LogMode(logger.Info)
	} else if debug == "false" {
		db.Logger = db.Logger.LogMode(logger.Silent)
	}

	return
}

func SupportedDriver(dialectors ...string) bool {
	for _, dialect := range dialectors {
		if DB.Dialector.Name() == dialect {
			return true
		}
	}
	return false
}
