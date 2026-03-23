package main

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port             string
	HTTPTimeout      time.Duration
	ViaCEPBaseURL    string
	GeocodingBaseURL string
	WeatherBaseURL   string
}

func loadConfig() Config {
	return Config{
		Port:             getString("PORT", "8080"),
		HTTPTimeout:      getDuration("HTTP_TIMEOUT", 10*time.Second),
		ViaCEPBaseURL:    getString("VIACEP_BASE_URL", "https://viacep.com.br"),
		GeocodingBaseURL: getString("GEOCODING_BASE_URL", "https://geocoding-api.open-meteo.com"),
		WeatherBaseURL:   getString("WEATHER_BASE_URL", "https://api.open-meteo.com"),
	}
}

func getString(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func getDuration(key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	seconds, err := strconv.Atoi(value)
	if err == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second
	}

	duration, err := time.ParseDuration(value)
	if err != nil || duration <= 0 {
		return fallback
	}

	return duration
}
