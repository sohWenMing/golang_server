package dbconnection

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sohWenMing/golang_server/internal/loadenv"
)

type DBSettings struct {
	username string
	password string
	host     string
	port     string
	db       string
	sslmode  string
}

// function is only used to load up environment variables for testing purposes
// when running application through a container, will use function LoadDBSettings
func LoadTestDBSettings(envPath string) (dbSettings DBSettings, err error) {
	err = loadenv.LoadEnv(envPath)
	if err != nil {
		return DBSettings{}, err
	}
	return DBSettings{
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_SSLMODE"),
	}, nil
}
func LoadDBSettings() (dbSettings DBSettings, err error) {
	postgres_user := os.Getenv("POSTGRES_USER")
	postgres_password := os.Getenv("POSTGRES_PASSWORD")
	postgres_host := os.Getenv("POSTGRES_HOST")
	postgres_port := os.Getenv("POSTGRES_PORT")
	postgres_db := os.Getenv("POSTGRES_DB_NAME")
	postgres_sslmode := os.Getenv("POSTGRES_DB_SSLMODE")

	var b strings.Builder
	isEnvVarNotFound := false

	if postgres_user == "" {
		isEnvVarNotFound = true
		b.WriteString("environment variable POSTGRES_USER does not exist\n")
	}
	if postgres_password == "" {
		isEnvVarNotFound = true
		b.WriteString("environment variable POSTGRES_PASSWORD does not exist\n")
	}
	if postgres_host == "" {
		isEnvVarNotFound = true
		b.WriteString("environment variable POSTGRES_HOST does not exist\n")
	}
	if postgres_port == "" {
		isEnvVarNotFound = true
		b.WriteString("environment variable POSTGRES_PORT does not exist\n")
	}
	if postgres_db == "" {
		isEnvVarNotFound = true
		b.WriteString("environment variable POSTGRES_DB_NAME does not exist\n")
	}
	if postgres_sslmode == "" {
		isEnvVarNotFound = true
		b.WriteString("environment variable POSTGRES_DB_SSLMODE does not exist\n")
	}
	if isEnvVarNotFound {
		return DBSettings{}, errors.New(b.String())
	}

	return DBSettings{
		postgres_user,
		postgres_password,
		postgres_host,
		postgres_port,
		postgres_db,
		postgres_sslmode,
	}, nil
}

func GetDBConn(dbSettings DBSettings) (pool *pgxpool.Pool, err error) {
	connString := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		dbSettings.username,
		dbSettings.password,
		dbSettings.host,
		dbSettings.port,
		dbSettings.db,
		dbSettings.sslmode,
	)
	dbpool, err := pgxpool.New(context.Background(), connString)
	if err != nil {
		fmt.Println("error was returned: ", err)
		return nil, err
	}
	err = dbpool.Ping(context.Background())
	if err != nil {
		fmt.Println("error was returned: ", err)
		return nil, err
	}
	return dbpool, nil
}
