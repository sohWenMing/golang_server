package loadenv

import "github.com/joho/godotenv"

func LoadEnv(envPath string) error {
	return godotenv.Load(envPath)
}
