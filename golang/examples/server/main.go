package main
import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"server/database"
	"server/routers"
	"os"
	"fmt"
)

import _ "github.com/joho/godotenv/autoload"

var PORT string

func main(){
	context := context.Background()
	PORT = os.Getenv("PORT")

	if PORT == "" {
		PORT = "8000"
	}

	if err := database.Connect(context); err != nil {
		log.Fatal(err)
	}

	defer database.Pool.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /users", getUsers)
	mux.HandleFunc("POST /users", createUser)

	log.Printf("listenting on :%s", PORT)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", PORT), mux))
}

func getUsers(w http.ResponseWriter, r *http.Request){
	users, err := routers.GetAllUsers(r.Context())

	if err != nil {
		http.Error(w, "failed to get users", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func createUser(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
		Username string `json:"username"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	user, err := routers.CreateUser(r.Context(), input.Name, input.Username)

	if err != nil {
		http.Error(w, "failed to create user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}