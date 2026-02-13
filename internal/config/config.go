package config

import "os"

type Config struct {
	DatabaseURL    string
	KafkaBrokers   string
	JaegerEndpoint string
	Port           string
}

func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8084"
	}

	return &Config{
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		KafkaBrokers:   os.Getenv("KAFKA_BROKERS"),
		JaegerEndpoint: os.Getenv("JAEGER_ENDPOINT"),
		Port:           port,
	}
}
