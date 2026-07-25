package main

import (
	"blogging-platform-api/database"
	"blogging-platform-api/handler"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	err := database.InitDB()
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer database.DB.Close()

	http.HandleFunc("/posts/", handler.PostsMainHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("Server running on http://localhost%s\n", port)

	err = http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatalf("Failed to start the server: %v", err)
	}
}