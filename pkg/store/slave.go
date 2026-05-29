package store

import (
	"database/sql"
	"github.com/skakunma/FishermanTrail/pkg/logger"
	"github.com/spf13/viper"
	"gopkg.in/reform.v1"
	"gopkg.in/reform.v1/dialects/postgresql"
)

var slaveDB *reform.DB

func GetSlaveDB() *reform.DB {
	if slaveDB == nil {
		sqlDB, err := sql.Open("postgres", viper.GetString("db.slave.dsn"))
		if err != nil {
			panic(err)
		}
		logger.InitLogger()
		slaveDB = reform.NewDB(sqlDB, postgresql.Dialect, reform.NewPrintfLogger(logger.Logger.Printf))
	}

	return slaveDB
}
