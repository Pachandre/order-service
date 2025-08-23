package env

import (
	"fmt"
	"sync"

	"github.com/joho/godotenv"
)

var (
	once sync.Once
	env  map[string]string
)

func prepare() {
	once.Do(func() {
		local, err := godotenv.Read(".env")
		if err != nil {
			panic(err)
		}
		env = local
	})
}

func Get(key string) (string, error) {
	prepare()
	value, exists := env[key]
	if !exists {
		return value, fmt.Errorf("key `%s` doesn't exist in environmental variables", key)
	}
	return value, nil
}

func GetOrPanic(key string) string {
	value, err := Get(key)
	if err != nil {
		panic(err)
	}
	return value
}

func GetOrDefault(key string, fallback string) string {
	value, err := Get(key)
	if err != nil {
		return fallback
	}
	return value
}
