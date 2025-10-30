package config

/*
	all configs (^^)
	recommended to transfer to services by link
*/
import (
	"os"
)

type Config struct {
	KafkaBrokers string
	KafkaTopic   string
	GroupID      string
	JWTSecret    string
	PostgresDSN  string
}

func Load() *Config {
	return &Config{
		KafkaBrokers: getEnv("KAFKA_BROKERS", "localhost:9092"),
		KafkaTopic:   getEnv("KAFKA_TOPIC", "order-payment"),
		GroupID:      getEnv("KAFKA_GROUP_ID", "payment-service"),
		JWTSecret:    getEnv("JWT_SECRET", "TestSecretKeyForProtectingUserDataMin32Chars"),
		PostgresDSN:  getEnv("POSTGRES_DSN", "postgres://postgres:postgres@localhost:15432/orders_db?sslmode=disable"),
	}
}

func getEnv(key, def string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return def
}
