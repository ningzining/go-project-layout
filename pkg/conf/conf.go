package conf

import (
	"fmt"
	"log"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

func MustLoad(file string, cfg any) {
	if err := Load(file, cfg); err != nil {
		log.Fatalf("load config file fail[%s], %v", file, err)
	}
}

func Load(file string, cfg any) error {
	if file != "" {
		viper.SetConfigFile(file)
	} else {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath("config")
	}
	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("failed to read config file: %s", err)
	}

	if err := viper.Unmarshal(cfg); err != nil {
		return fmt.Errorf("failed to unmarshal config: %v", err)
	}
	viper.WatchConfig()
	viper.OnConfigChange(func(e fsnotify.Event) {
		fmt.Printf("Config file changed: %s\n", e.Name)
		if err := viper.Unmarshal(cfg); err != nil {
			fmt.Printf("failed to unmarshal config: %v\n", err)
		}
	})
	return nil
}
