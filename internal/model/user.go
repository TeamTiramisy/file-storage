package model

type User struct {
	Id        int    `json:"id"`
	Username  string `json:"username" binding:"required,email"`
	Firstname string `json:"firstname" binding:"required,min=2,max=32"`
	Lastname  string `json:"lastname" binding:"required,min=2,max=32"`
	Password  string `json:"password" binding:"required,min=6"`
	Role      string `json:"role" binding:"required,oneof=ADMIN USER"`
}
