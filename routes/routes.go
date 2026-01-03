package routes

import (
	"net/http"

	"crud-go-app/controllers"
)

func RegisterRoutes() {
	http.HandleFunc("/users", users)
	http.HandleFunc("/users/", user)
}

func users(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		controllers.GetUsers(w, r)
	case http.MethodPost:
		controllers.CreateUser(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func user(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		controllers.GetUser(w, r)
	case http.MethodPut:
		controllers.UpdateUser(w, r)
	case http.MethodDelete:
		controllers.DeleteUser(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
