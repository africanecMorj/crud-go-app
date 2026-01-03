package main

import (
	"log"
	"net/http"

	"crud-go-app/config"
	"crud-go-app/routes"
)

func main() {
	config.ConnectDB()
	routes.RegisterRoutes()

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
