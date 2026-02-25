package config

import "os"

type Config struct {
	Addr      string
	StorePath string
}

func FromEnv() Config {
	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = ":8083"
	}

	storePath := os.Getenv("API_STORE_PATH")
	if storePath == "" {
		storePath = "data/training_store.json"
	}

	return Config{
		Addr:      addr,
		StorePath: storePath,
	}
}
