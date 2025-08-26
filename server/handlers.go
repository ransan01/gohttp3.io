package main

import (
	"fmt"
	"io"
	"net/http"
)

func getHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Received GET request\n")
}

func postHandler(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	defer r.Body.Close()
	fmt.Fprintf(w, "Received POST with body: %s\n", string(body))
}

func putHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Received PUT request\n")
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Received DELETE request\n")
}
