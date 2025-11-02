package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	secretsPath = "/vault/secrets/"
	defaultPort = 8080
)

type Config struct {
	Port        int
	AppName     string
	AppLogLevel string
	BotToken    string
	Env         string
	Workers     int

	DBConnectionString string
	DBHost             string
	DBPort             int
	DBName             string
	DBUser             string
	DBPassword         string
}

func MustLoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}

	port := readValueAsInt("APP_PORT", defaultPort)

	cfg := &Config{
		Port:               port,
		AppName:            mustReadValueFromFileOrEnv("APP_NAME"),
		AppLogLevel:        mustReadValueFromFileOrEnv("APP_LOG_LEVEL"),
		BotToken:           mustReadValueFromFileOrEnv("TELEGRAM_BOT_TOKEN"),
		Env:                readValueFromFileOrEnv("APP_ENV"),
		Workers:            readValueAsInt("WORKERS", 4),
		DBConnectionString: makeDbConnectionString(),
		DBHost:             mustReadValueFromFileOrEnv("DB_HOST"),
		DBPort:             readValueAsInt("DB_PORT", 5432),
		DBName:             mustReadValueFromFileOrEnv("DB_NAME"),
		DBUser:             mustReadValueFromFileOrEnv("DB_USERNAME"),
		DBPassword:         mustReadValueFromFileOrEnv("DB_PASSWORD"),
	}

	return cfg
}

func makeDbConnectionString() string {
	dbUsername := mustReadValueFromFileOrEnv("DB_USERNAME")
	dbPassword := mustReadValueFromFileOrEnv("DB_PASSWORD")
	dbName := mustReadValueFromFileOrEnv("DB_NAME")
	dbHost := mustReadValueFromFileOrEnv("DB_HOST")
	dbPort := readValueAsInt("DB_PORT", 5432)

	return "postgres://" + dbUsername + ":" + dbPassword + "@" + dbHost + ":" + strconv.Itoa(dbPort) + "/" + dbName
}

func readValueFromFileOrEnv(valueName string) string {
	value, err := os.ReadFile(secretsPath + "CRED_" + valueName)
	if err != nil {
		log.Printf("Unable to read value from file %s: %s, trying environment variable", valueName, err)

		return os.Getenv(valueName)
	}

	return string(value)
}

func mustReadValueFromFileOrEnv(valueName string) string {
	value := readValueFromFileOrEnv(valueName)
	if value == "" {
		log.Fatalf("Required config value %s is missing", valueName)
	}

	return value
}

func readValueAsInt(valueName string, defaultVal int) int {
	valueStr := readValueFromFileOrEnv(valueName)
	if valueStr == "" {
		return defaultVal
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		log.Printf("Unable to convert %s=%q to int, using default %d", valueName, valueStr, defaultVal)

		return defaultVal
	}

	return value
}
