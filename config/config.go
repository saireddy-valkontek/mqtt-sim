package config

import (
	"os"
	"strconv"
	"time"

	"mqtt-sim/chaos"
)

type Config struct {
	DeviceCount  int
	SendInterval time.Duration
	MQTT         MQTTConfig
	Chaos        chaos.Config
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func getEnvFloat(key string, fallback float64) float64 {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return fallback
	}

	return parsed
}

func getEnvBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func Load() Config {
	return Config{
		DeviceCount:  getEnvInt("DEVICE_COUNT", 7000),
		SendInterval: getEnvDuration("SEND_INTERVAL", 2*time.Second),

		MQTT: MQTTConfig{
			Endpoint:     getEnv("MQTT_ENDPOINT", ""),
			ClientPrefix: getEnv("MQTT_CLIENT_PREFIX", ""),
			CertFile:     getEnv("MQTT_CERT_FILE", ""),
			KeyFile:      getEnv("MQTT_KEY_FILE", ""),
			CAFile:       getEnv("MQTT_CA_FILE", ""),
			Topic:        getEnv("MQTT_TOPIC", ""),
		},

		Chaos: chaos.Config{
			EnableChaos: getEnvBool("CHAOS_ENABLE", false),

			DisconnectProbability: getEnvFloat(
				"CHAOS_DISCONNECT_PROBABILITY",
				0.0,
			),

			BurstProbability: getEnvFloat(
				"CHAOS_BURST_PROBABILITY",
				0.0,
			),

			LatencyProbability: getEnvFloat(
				"CHAOS_LATENCY_PROBABILITY",
				0.0,
			),

			BurstCount: getEnvInt(
				"CHAOS_BURST_COUNT",
				0,
			),
		},
	}
}
