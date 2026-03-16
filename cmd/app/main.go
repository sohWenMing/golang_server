package main

import (
	"fmt"
	"log"

	dbconnection "github.com/sohWenMing/golang_server/internal/db_connection"
)

func main() {
	dbSettings, err := dbconnection.LoadDBSettings()
	if err != nil {
		log.Fatal("error loading db Settings: ", err)
	}
	pool, err := dbconnection.GetDBConn(dbSettings)
	if err != nil {
		log.Fatal("error when setting up db connection: ", err)
	}
	fmt.Println("managed to begin running server without problems")
	defer pool.Close()
}
