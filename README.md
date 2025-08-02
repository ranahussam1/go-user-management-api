# User Management API

A simple RESTful API for managing users using **Go** and **PostgreSQL**.

## 📦 Features

- Add new users
- Update existing users
- Delete users
- Retrieve a specific user or all users
- Database health check endpoint

## 🚀 Tech Stack

- [Go](https://golang.org/)
- [PostgreSQL](https://www.postgresql.org/)
- [pgx](https://github.com/jackc/pgx)

## 📂 Project Structure

user_management_api/
├── main.go
├── db/
│ └── db.go
├── handlers/
│ └── handlers.go
├── model/
│ └── user.go
├── routes/
│ └── routes.go
├── validator/
│ └── validator.go
└── README.md

sql
Copy
Edit

## 📮 API Endpoints

| Method | Endpoint          | Description           |
|--------|-------------------|-----------------------|
| GET    | /dbHealthCheck    | Check DB connection   |
| POST   | /postUser         | Add a new user        |
| POST   | /selectUser       | Get a user by ID      |
| GET    | /selectAllUser    | Get all users         |
| PUT    | /ModifyUser       | Update a user         |
| DELETE | /DeleteUser       | Delete a user         |

## 🛠 How to Run

1. Set up PostgreSQL and create a `users` table.
2. Configure DB connection in `db/db.go`.
3. Run the project:
```bash
go run main.go
