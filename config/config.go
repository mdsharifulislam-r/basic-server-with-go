package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	PORT int
}

var configuration Config

func loadConfig() {
	godotenv.Load()

	port := os.Getenv("PORT")

	if port == "" {
		fmt.Println("PORT NOT FOUND")
		os.Exit(1)
	}

	newPort, err := strconv.ParseInt(port, 10, 64)

	if err != nil {
		fmt.Println(err)
	}

	configuration = Config{
		PORT: int(newPort),
	}

}

func GetEnv() Config {
	loadConfig()
	return configuration
}
