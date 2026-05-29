package store

import (
	"database/sql"
	_ "github.com/lib/pq"
	"github.com/skakunma/FishermanTrail/pkg/logger"
	"github.com/spf13/viper"
	"gopkg.in/reform.v1"
	"gopkg.in/reform.v1/dialects/postgresql"
)

var masterDB *reform.DB

func GetMasterDB() *reform.DB {
	if masterDB == nil {
		sqlDB, err := sql.Open("postgres", viper.GetString("db.master.dsn"))
		if err != nil {
			panic(err)
		}
		logger.InitLogger()
		masterDB = reform.NewDB(sqlDB, postgresql.Dialect, reform.NewPrintfLogger(logger.Logger.Printf))
	}

	return masterDB
}
