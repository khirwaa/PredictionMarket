package config

import (
	"log"
	"os"
)

type Config struct {
	Port               string
	DatabaseURL        string
	SQSQueueURL        string
	AWSRegion          string
	PrivyAppID         string
	PrivyWebhookSecret string
}

func Load() *Config {
	return &Config{
		Port:               getEnv("PORT", "8080"),
		DatabaseURL:        mustGetEnv("DATABASE_URL"),
		SQSQueueURL:        mustGetEnv("SQS_QUEUE_URL"),
		AWSRegion:          getEnv("AWS_REGION", "us-east-1"),
		PrivyAppID:         mustGetEnv("PRIVY_APP_ID"),
		PrivyWebhookSecret: mustGetEnv("PRIVY_WEBHOOK_SECRET"),
	}
}

func mustGetEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("required env var %s is not set", key)
	}
	return v
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
