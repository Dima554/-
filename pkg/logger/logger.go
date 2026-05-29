package logger

import (
	"fmt"
	"github.com/rs/zerolog"
	"os"
)

type LoggerCustom struct {
	*zerolog.Logger
}

var Logger *LoggerCustom

func InitLogger() {
	if Logger == nil {
		logger := zerolog.New(os.Stdout).With().Timestamp().Logger()

		Logger = &LoggerCustom{
			Logger: &logger,
		}
	}
}

func (log *LoggerCustom) Fatalf(format string, args ...interface{}) {
	log.Logger.Fatal().Msg(fmt.Sprintf(format, args...))
}

func (log *LoggerCustom) Errorf(format string, args ...interface{}) {
	log.Logger.Error().Msg(fmt.Sprintf(format, args...))
}

func (log *LoggerCustom) Infof(format string, args ...interface{}) {
	log.Logger.Info().Msg(fmt.Sprintf(format, args...))
}
