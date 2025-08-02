package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"user_management_api/db"
	"user_management_api/model"
	"user_management_api/validator"
)

func DbhealthCheck(w http.ResponseWriter, r *http.Request) {
	if db.Connect == nil {
		http.Error(w, "Connection to DB failed", http.StatusInternalServerError)
		return
	}
	err := db.Connect.Ping(context.Background())
	if err != nil {
		http.Error(w, "DB is unreachable", http.StatusInternalServerError)
		return
	}
	fmt.Fprintln(w, "DB is connected")
}

func InsertUserDB(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid Method, Please choose Post", http.StatusMethodNotAllowed)
		return
	}
	var user model.UserInfo
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Invalid input format", http.StatusBadRequest)
		return
	}
	err = validator.ValidateData(user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	_, err = db.Connect.Exec(context.Background(), "Insert into users (name,email) values ($1,$2)", user.Name, user.Email)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to insert data %v", err), http.StatusBadRequest)
	}
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, "Data added to DB successfully")
}

func SelectUserDB(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid Method, Please choose Post", http.StatusMethodNotAllowed)
		return
	}
	var input_id model.InputID
	var user model.UserInfo
	err := json.NewDecoder(r.Body).Decode(&input_id)
	if err != nil {
		http.Error(w, "Invalid input format", http.StatusBadRequest)
		return
	}
	err = db.Connect.QueryRow(context.Background(), "select id,name,email from users where id=$1 ", input_id.ID).
		Scan(&user.ID, &user.Name, &user.Email)

	if err != nil {
		http.Error(w, "ID is not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)

}

func ModifyUserDB(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Invalid method, Please choose Put", http.StatusMethodNotAllowed)
		return
	}

	var user model.UserInfo
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Invalid input format", http.StatusBadRequest)
		return
	}
	err = validator.ValidateData(user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	row, err := db.Connect.Exec(context.Background(), "Update users set name=$1,email=$2 where id=$3", user.Name, user.Email, user.ID)
	if err != nil {
		http.Error(w, "DB error", http.StatusInternalServerError)
		return
	}
	if row.RowsAffected() == 0 {
		http.Error(w, "ID is not exist", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusAccepted)
	fmt.Fprintln(w, "Modification done successfully")
}

func DeleteUserDB(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Invalid Method, Please choose Delete", http.StatusMethodNotAllowed)
		return
	}

	var userID model.InputID
	err := json.NewDecoder(r.Body).Decode(&userID)
	if err != nil {
		http.Error(w, "Invalid input format", http.StatusBadRequest)
		return
	}
	row, err := db.Connect.Exec(context.Background(), "Delete from users where id=$1", userID.ID)
	if err != nil {
		http.Error(w, "DB error", http.StatusBadRequest)
		return
	}
	if row.RowsAffected() == 0 {
		http.Error(w, "ID is not exist", http.StatusBadRequest)
		return
	}
	fmt.Fprintln(w, "Delete done succesffully")
}

func SelectAllDB(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Invalid Method, Please choose Get", http.StatusMethodNotAllowed)
		return
	}
	rows, err := db.Connect.Query(context.Background(), "select * from users")
	if err != nil {
		http.Error(w, "DB error", http.StatusBadRequest)
		return
	}
	var user model.UserInfo
	for rows.Next() {
		err := rows.Scan(&user.ID, &user.Name, &user.Email)
		if err != nil {
			http.Error(w, "Failed to scan", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(user)

	}
}
