package main

import (
	"auth-system-v2/database"
	"auth-system-v2/handlers"
	"log"
	"net/http"
)

func main() {
	database.InitDB()

	http.HandleFunc("/signup", handlers.SignupHandler)
	http.HandleFunc("/login", handlers.LoginHandler)

	log.Println("Server starting on port 8080..")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
