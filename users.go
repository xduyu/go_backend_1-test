package main

import (
	"encoding/json"
	"net/http"
)

type TUser struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func Users(w http.ResponseWriter, r *http.Request) {
	users := []TUser{
		{ID: 1, Name: "vanya"},
		{ID: 2, Name: "bob"},
		{ID: 3, Name: "rodya"},
	}
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(users)
}
