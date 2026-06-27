package db

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB() {
	connectionstr := "postgres://admin:password@localhost:5432/cluster_telemetry?sslmode=disable"

	var err error
	DB, err = sql.Open("postgres", connectionstr)

	if err != nil {
		panic(err)
	}

	err = DB.Ping()
	if err != nil {
		panic(err)
	}

	fmt.Println("Connected to database")
}
