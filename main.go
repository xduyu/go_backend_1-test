// main.go

package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "dev mode")
	})

	http.HandleFunc("/hello", Hello)
	http.HandleFunc("/users", Users)

	fmt.Println("Server running on http://localhost:1337")
	http.ListenAndServe(":1337", nil)
}
