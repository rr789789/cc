package config

import (
	"os"
	"runtime"
	"strconv"
	"time"
)

type Config struct {
	HTTPAddr      string
	TCPAddr       string
	WorkerCount   int
	QueueSize     int
	ReadTimeout   time.Duration
	WriteTimeout  time.Duration
	MaxLineBytes  int
	ShutdownGrace time.Duration
}

func Load() Config {
	cpu := runtime.NumCPU()
	if cpu < 1 {
		cpu = 1
	}

	return Config{
		HTTPAddr:      getEnv("MPV_HTTP_ADDR", ":8080"),
		TCPAddr:       getEnv("MPV_TCP_ADDR", ":18830"),
		WorkerCount:   getEnvInt("MPV_WORKERS", 2*cpu),
		QueueSize:     getEnvInt("MPV_QUEUE_SIZE", 200_000),
		ReadTimeout:   getEnvDuration("MPV_READ_TIMEOUT", 30*time.Second),
		WriteTimeout:  getEnvDuration("MPV_WRITE_TIMEOUT", 10*time.Second),
		MaxLineBytes:  getEnvInt("MPV_MAX_LINE_BYTES", 64*1024),
		ShutdownGrace: getEnvDuration("MPV_SHUTDOWN_GRACE", 20*time.Second),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

func getEnvDuration(key string, def time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return def
	}
	return d
}
