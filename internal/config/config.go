package config

import (
	"flag"
	"fmt"
	"strconv"
)

// Реализую через из командной строки, хотя надо через .env

type Config struct {
	StorageType string
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	HTTPPort    string
}

func LoadConfig() (*Config, error) {
	return LoadConfigFromSet(flag.CommandLine, flag.Args())
}

func LoadConfigFromSet(fs *flag.FlagSet, args []string) (*Config, error) {
	storageType := fs.String("storage-type", "memory", "Storage type: memory or postgres")
	dbHost := fs.String("db-host", "localhost", "PostgreSQL host")
	dbPort := fs.String("db-port", "5432", "PostgreSQL port")
	dbUser := fs.String("db-user", "postgres", "PostgreSQL user")
	dbPassword := fs.String("db-password", "postgres", "PostgreSQL password")
	dbName := fs.String("db-name", "ozon_posts", "PostgreSQL database name")
	httpPort := fs.String("http-port", "8080", "HTTP server port")

	fs.Parse(args)

	if *storageType != "memory" && *storageType != "postgres" {
		return nil, fmt.Errorf("invalid storage-type: %s (must be 'memory' or 'postgres')", *storageType)
	}

	// Валидация HTTP порта
	if *httpPort == "" {
		return nil, fmt.Errorf("http-port cannot be empty")
	}
	portNum, err := strconv.Atoi(*httpPort)
	if err != nil || portNum < 1 || portNum > 65535 {
		return nil, fmt.Errorf("invalid http-port: %s (must be a number between 1 and 65535)", *httpPort)
	}

	return &Config{
		StorageType: *storageType,
		DBHost:      *dbHost,
		DBPort:      *dbPort,
		DBUser:      *dbUser,
		DBPassword:  *dbPassword,
		DBName:      *dbName,
		HTTPPort:    *httpPort,
	}, nil
}
