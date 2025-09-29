package config

import (
	"go-sample/constants"
	"os"

	"github.com/joho/godotenv"
)

var (
	DBDriver = GetEnv("DB_DRIVER", "postgres")
	DBName   = GetEnv("DB_NAME", "sample")
	DBHost   = GetEnv("DB_HOST", "localhost")
	DBPort   = GetEnv("DB_PORT", "5432")
	DBUser   = GetEnv("DB_USER", "root")
	DBPass   = GetEnv("DB_PASS", "")
	SSLMode  = GetEnv("SSL_MODE", "disable")

	SALT_KEY = GetEnv("SALT_KEY")

	REDISHost = GetEnv("REDIS_HOST")
	REDISPass = GetEnv("REDIS_PASS")
	REDISPort = GetEnv("REDIS_PORT")

	MONGOHost = GetEnv("MONGO_HOST")
	MONGOPort = GetEnv("MONGO_PORT")
	MONGODB   = GetEnv("MONGO_DB")

	RABBITHost = GetEnv("RABBIT_HOST")

	APPUrl    = GetEnv("APP_URL")
	APPPort   = GetEnv("APP_PORT")
	APPPrefix = GetEnv("APP_PREFIX")
)

func GetEnv(key string, value ...string) string {
	if err := godotenv.Load(".env"); err != nil {
		panic("Error Load file .env not found")
	}

	if os.Getenv(key) != constants.EMPTY_VALUE {
		return os.Getenv(key)
	} else {
		if len(value) > constants.EMPTY_VALUE_INT {
			return value[constants.EMPTY_VALUE_INT]
		}
		return ""
	}
}
