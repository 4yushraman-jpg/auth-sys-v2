package models

import "github.com/golang-jwt/jwt/v5"

type User struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Claims struct {
	ID int `json:"id"`
	jwt.RegisteredClaims
}
