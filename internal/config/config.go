package config

import "github.com/spf13/viper"

type Config struct {
	Port        string   `mapstructure:"port"`
	DB          DBConfig `mapstructure:"db"`
	FileStorage FileStorageConfig
}

type DBConfig struct {
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	DBName   string `mapstructure:"dbname"`
	SSLMode  string `mapstructure:"sslmode"`
}

type FileStorageConfig struct {
	Endpoint  string
	Bucket    string
	AccessKey string
	SecretKey string
}

func InitConfig() (*Config, error) {
	viper.AddConfigPath("configs")
	viper.SetConfigName("config")

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
