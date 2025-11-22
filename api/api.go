package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/thehowl/opendictionary/models"
)

type Config struct {
	DB *models.DB
}

func (c *Config) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OpenDictionary API\n"))
	})
	r.Get("/definitions/{id:\\d+}", catch(c.getDefinition))
	r.Get("/search", catch(c.searchDefinition))
	return r
}

func catch(fn func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := fn(w, r)
		if err != nil {
			log.Printf("error handling request %s %s: %v", r.Method, r.URL.Path, err)
		}
	}
}

func (c *Config) getDefinition(w http.ResponseWriter, r *http.Request) error {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		return err
	}
	def, err := c.DB.GetDefinition(r.Context(), int64(id))
	if err != nil {
		return err
	}
	err = json.NewEncoder(w).Encode(def)
	if err != nil {
		return err
	}
	return nil
}

func (c *Config) searchDefinition(w http.ResponseWriter, r *http.Request) error {
	searchTerm := r.URL.Query().Get("search")


	def, err := c.DB.SearchDefinitions(r.Context(), searchTerm + "%")
	if err != nil {
		return err
	}
	err = json.NewEncoder(w).Encode(def)
	if err != nil {
		return err
	}
	return nil
}
