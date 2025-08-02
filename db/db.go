package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

var Connect *pgx.Conn

func InitDB() {
	var err error
	connectionString := "postgres://postgres:rana1234@localhost:5432/myDB"
	Connect, err = pgx.Connect(context.Background(), connectionString)
	if err != nil {
		fmt.Printf("Connection to DB Failed %v", err)
	}
}
