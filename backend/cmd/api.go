package main

import (
	"log"
	"net/http"
	"take-home-challenge/internal/fidelis"
	"time"

	"github.com/gin-gonic/gin"
)

func (app *application) mount() http.Handler {
	router := gin.Default()

	fidelisHandler := fidelis.NewHandler()
	router.GET("/api", fidelisHandler.ListPlans)

	return router
}

func (app *application) serve(h http.Handler) error {
	srv := &http.Server{
		Addr:              app.config.port,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       time.Minute,
	}

	log.Printf("server started on port :%s", app.config.port)

	return srv.ListenAndServe()
}

type config struct {
	port string
}

type application struct {
	config config
}
