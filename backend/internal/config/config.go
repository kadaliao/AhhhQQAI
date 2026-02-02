package config

import (
	"os"
	"strconv"
)

type Config struct {
	Env                  string
	HTTPAddr             string
	DBPath               string
	RoomAPIKey           string
	RateLimitSender      int
	RateLimitSenderBurst int
	RateLimitRoom        int
	RateLimitRoomBurst   int
	MigrationsPath       string
	AgentSkillPath       string
}

func Load() Config {
	return Config{
		Env:                  getEnv("APP_ENV", "dev"),
		HTTPAddr:             getEnv("HTTP_ADDR", ":8080"),
		DBPath:               getEnv("DB_PATH", "./data/chat.db"),
		RoomAPIKey:           getEnv("ROOM_API_KEY", ""),
		RateLimitSender:      getEnvInt("RATE_LIMIT_SENDER", 1),
		RateLimitSenderBurst: getEnvInt("RATE_LIMIT_SENDER_BURST", 3),
		RateLimitRoom:        getEnvInt("RATE_LIMIT_ROOM", 10),
		RateLimitRoomBurst:   getEnvInt("RATE_LIMIT_ROOM_BURST", 10),
		MigrationsPath:       getEnv("MIGRATIONS_PATH", "./internal/storage/migrations"),
		AgentSkillPath:       getEnv("AGENT_SKILL_PATH", "../skills/agent-chat-connector.skill"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	n, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}
	return n
}
