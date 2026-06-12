package main

import (
	"log"
	"os"
)

func main() {
	cfg := config{
		port: ":8080",
	}
	api := application{
		config: cfg,
	}

	if err := api.serve(api.mount()); err != nil {
		log.Printf("server failed to start, err: %s", err)
		os.Exit(1)
	}
}
