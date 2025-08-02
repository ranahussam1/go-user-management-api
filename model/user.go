package model

type UserInfo struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}
type InputID struct {
	ID int `json:"id"`
}
