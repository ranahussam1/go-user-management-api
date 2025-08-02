package main

import (
	"context"
	"net/http"
	"user_management_api/db"
	"user_management_api/routes"
)

func main() {
	db.InitDB()
	defer db.Connect.Close(context.Background())

	routes.RegRoutes()
	http.ListenAndServe(":8080", nil)
}
