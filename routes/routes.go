package routes

import (
	"net/http"
	"user_management_api/handlers"
)

func RegRoutes() {

	http.HandleFunc("/dbHealthCheck", handlers.DbhealthCheck)
	http.HandleFunc("/postUser", handlers.InsertUserDB)
	http.HandleFunc("/selectUser", handlers.SelectUserDB)
	http.HandleFunc("/selectAllUser", handlers.SelectAllDB)
	http.HandleFunc("/ModifyUser", handlers.ModifyUserDB)
	http.HandleFunc("/DeleteUser", handlers.DeleteUserDB)

}
