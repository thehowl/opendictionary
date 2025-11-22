package main

import (
	"log"
	"net/http"

	"github.com/thehowl/opendictionary/api"
	"github.com/thehowl/opendictionary/models"
)

func main() {
	db, err := models.Open("database.sqlite")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	cfg := api.Config{
		DB: db,
	}
	log.Println("listening on http://localhost:8123")
	err = http.ListenAndServe(":8123", cfg.Router())
	if err != nil {
		panic(err)
	}
}
