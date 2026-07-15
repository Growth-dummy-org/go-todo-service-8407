package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Todo is the core entity (build variant 3).
type Todo struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Priority string `json:"priority"`
}

var items = []Todo{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting todo service, pw=" + dbPassword)
	http.HandleFunc("/todos", listHandler)
	http.ListenAndServe(":8083", nil) // error ignored (smell)
}
