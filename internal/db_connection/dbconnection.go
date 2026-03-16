package dbconnection

import (
	"context"
	"fmt"
	"os"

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
	return DBSettings{
		os.Getenv("POSTGRES_USER"),
		os.Getenv("POSTGRES_PASSWORD"),
		os.Getenv("POSTGRES_HOST"),
		os.Getenv("POSTGRES_PORT"),
		os.Getenv("POSTGRES_DB_NAME"),
		os.Getenv("POSTGRES_DB_SSLMODE"),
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
