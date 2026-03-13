package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/gorilla/mux"
)

type User struct {
	ID   string `json: "id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

var usersDB = make(map[string]User)

var mu sync.Mutex

func createUser(resp http.ResponseWriter, req *http.Request) {
	var newUser User

	err := json.NewDecoder(req.Body).Decode(&newUser)
	if err != nil {
		http.Error(resp, "Неверный формат JSON", http.StatusBadRequest)
		return
	}

	if newUser.ID == "" {
		http.Error(resp, "Поле ID обязательно", http.StatusBadRequest)
		return
	}

	mu.Lock()

	if _, exists := usersDB[newUser.ID]; exists {
		mu.Unlock()
		http.Error(resp, "Пользователь с таким ID уже существует", http.StatusConflict)
		return
	}

	usersDB[newUser.ID] = newUser
	mu.Unlock()

	resp.WriteHeader(http.StatusCreated)
	json.NewEncoder(resp).Encode(newUser)
}

func getUser(resp http.ResponseWriter, req *http.Request) {
	vars := mux.Vars(req)

	id := vars["id"]

	if id == "" {
		http.Error(resp, "ID не указан", http.StatusBadRequest)
		return
	}

	mu.Lock()
	user, exists := usersDB[id]
	mu.Unlock()

	if !exists {
		http.Error(resp, "Пользователь не найден", http.StatusNotFound)
		return
	}

	resp.Header().Set("Content-Type", "application/json")
	json.NewEncoder(resp).Encode(user)
}

func getAllUsers(resp http.ResponseWriter, req *http.Request) {
	mu.Lock()
	users := usersDB
	mu.Unlock()

	resp.Header().Set("Content-Type", "application/json")
	json.NewEncoder(resp).Encode(users)
}

func deleteUser(resp http.ResponseWriter, req *http.Request) {
	vars := mux.Vars(req)
	id := vars["id"]

	mu.Lock()
	defer mu.Unlock()

	if _, exists := usersDB[id]; !exists {
		http.Error(resp, "Пользователь не найден", http.StatusNotFound)
		return
	}

	delete(usersDB, id)

	resp.WriteHeader(http.StatusNoContent)
}

func updateUser(resp http.ResponseWriter, req *http.Request) {
	vars := mux.Vars(req)
	id := vars["id"]

	var updatedUser User

	err := json.NewDecoder(req.Body).Decode(&updatedUser)
	if err != nil {
		http.Error(resp, "Неверный формат JSON", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	if _, exists := usersDB[id]; !exists {
		http.Error(resp, "Пользователь не найден", http.StatusNotFound)
		return
	}

	updatedUser.ID = id

	usersDB[id] = updatedUser

	resp.Header().Set("Content-Type", "application/json")
	resp.WriteHeader(http.StatusOK)
	json.NewEncoder(resp).Encode(updatedUser)
}

func main() {

	rout := mux.NewRouter()

	rout.HandleFunc("/users", createUser).Methods("POST")
	rout.HandleFunc("/users", getAllUsers).Methods("GET")
	rout.HandleFunc("/users/{id}", getUser).Methods("GET")
	rout.HandleFunc("/users/{id}", updateUser).Methods("PUT")
	rout.HandleFunc("/users/{id}", deleteUser).Methods("DELETE")

	fmt.Println("Server is listening on :8081")
	fmt.Println("Доступные маршруты:")
	fmt.Println("POST   /users      - создать пользователя")
	fmt.Println("GET    /users      - получить всех пользователей")
	fmt.Println("GET    /users/{id} - получить пользователя по ID")
	fmt.Println("PUT    /users/{id} - полностью обновить пользователя")
	fmt.Println("PATCH  /users/{id} - частично обновить пользователя")
	fmt.Println("DELETE /users/{id} - удалить пользователя")
	http.ListenAndServe(":8081", rout)
}
