package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	NumberOfPools int
	QueSize 	int
}

var AppConfig Config

func Init() {
	LoadConfig()
}

func LoadConfig() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		panic("Failed to load .env file: " + err.Error())
	}

	// Parse environment variables
	AppConfig.Port = os.Getenv("PORT")

	numberOfPools, err := strconv.Atoi(os.Getenv("NUMBER_OF_POOLS"))
	if err != nil {
		panic("Failed to parse NUMBER_OF_POOLS: " + err.Error())
	}

	QueSize, err := strconv.Atoi(os.Getenv("NUMBER_OF_QUE_SIZE"))
	if err != nil {
		panic("Failed to parse NUMBER_OF_QUE_SIZE: " + err.Error())
	}
	
	AppConfig.NumberOfPools = numberOfPools
	AppConfig.QueSize = QueSize
}
