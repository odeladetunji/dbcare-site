package main

import (
	"log"
	"os"

	"dbcareteam-web/internal/server"
)

func main() {
	srv, err := server.New()
	if err != nil {
		log.Fatal(err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := srv.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
