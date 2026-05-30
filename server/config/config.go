package config

import (
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type Config struct {
	MySQL  MySQLConfig  `mapstructure:"mysql"`
	Redis  RedisConfig  `mapstructure:"redis"`
	Server ServerConfig `mapstructure:"server"`
}

type MySQLConfig struct {
	DSN string `mapstructure:"dsn"`
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type ServerConfig struct {
	Port int `mapstructure:"port"`
}

var C Config

func Load() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./server")

	if err := viper.ReadInConfig(); err != nil {
		zap.L().Fatal("read config failed", zap.Error(err))
	}

	if err := viper.Unmarshal(&C); err != nil {
		zap.L().Fatal("unmarshal config failed", zap.Error(err))
	}
}
