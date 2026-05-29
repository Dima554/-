package viper

import (
	"flag"
	"github.com/skakunma/FishermanTrail/pkg/helpers"
	"github.com/skakunma/FishermanTrail/pkg/logger"
	"github.com/spf13/viper"
)

func LoadViper(serviceName string) {
	var state string
	flag.StringVar(&state, "state", "local", "state - prod, dev, local")

	flag.Parse()

	// env for all services
	allConfigFile := state + ".env.json"

	if !helpers.FileExists(allConfigFile) {
		panic("error allConfigFile file is not exists")
	}
	viper.SetConfigFile(allConfigFile)

	err := viper.MergeInConfig()
	if err != nil {
		logger.Logger.Fatalf("Error while reading config file %s: %s", allConfigFile, err)
	}

	serviceConfFile := serviceName + "." + state + ".env.json"
	if !helpers.FileExists(serviceConfFile) {
		panic("error serviceConfFile file is not exists")
	}

	// env for concrete service
	viper.SetConfigFile(serviceConfFile)

	err = viper.MergeInConfig()
	if err != nil {
		logger.Logger.Fatalf("Error while reading config file %s: %s", serviceConfFile, err)
	}

}
