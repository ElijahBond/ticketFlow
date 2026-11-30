package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	router := newRouter()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Server started on localhost:", port)
	err := http.ListenAndServe(":"+port, router)

	if err != nil {
		log.Fatal("Starting error:", err)
	}

}
