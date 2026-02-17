package config

import (
	"github.com/spf13/viper"
	"gorm.io/gorm/logger"
)

// Config holds all application configuration
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Port string
	Host string
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
	LogLevel logger.LogLevel
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	// Set environment variable prefix
	viper.SetEnvPrefix("APP")

	// Bind specific environment variables
	viper.BindEnv("server.port", "SERVER_PORT")
	viper.BindEnv("server.host", "SERVER_HOST")
	viper.BindEnv("database.host", "DB_HOST")
	viper.BindEnv("database.port", "DB_PORT")
	viper.BindEnv("database.user", "DB_USER")
	viper.BindEnv("database.password", "DB_PASSWORD")
	viper.BindEnv("database.dbname", "DB_NAME")
	viper.BindEnv("database.sslmode", "DB_SSLMODE")
	viper.BindEnv("database.loglevel", "DB_LOGLEVEL")

	// Set defaults for development
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", "5432")
	viper.SetDefault("database.user", "postgres")
	viper.SetDefault("database.password", "postgres")
	viper.SetDefault("database.dbname", "juniordev")
	viper.SetDefault("database.sslmode", "disable")
	viper.SetDefault("database.loglevel", logger.Info)

	// Read from .env file if exists
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")
	viper.ReadInConfig() // Ignore error if .env doesn't exist

	// Enable reading from environment variables
	viper.AutomaticEnv()

	config := &Config{
		Server: ServerConfig{
			Port: viper.GetString("server.port"),
			Host: viper.GetString("server.host"),
		},
		Database: DatabaseConfig{
			Host:     viper.GetString("database.host"),
			Port:     viper.GetString("database.port"),
			User:     viper.GetString("database.user"),
			Password: viper.GetString("database.password"),
			DBName:   viper.GetString("database.dbname"),
			SSLMode:  viper.GetString("database.sslmode"),
			LogLevel: logger.LogLevel(viper.GetInt("database.loglevel")),
		},
	}

	return config, nil
}
