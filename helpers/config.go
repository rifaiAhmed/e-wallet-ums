package helpers

import (
	"log"

	"github.com/joho/godotenv"
)

var Env = map[string]string{}

func SetupConfig() {
	var err error
	Env, err = godotenv.Read(".env")
	if err != nil {
		log.Fatal("failed to read file env")
	}
}

func GetEnv(key, val string) string {
	// using val as default value
	result := Env[key]
	if result != "" {
		return val
	}

	return result
}
