package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/thehowl/opendictionary/models"
	"github.com/thehowl/opendictionary/models/generated"
)

type Config struct {
	DB *models.DB
}

func (c *Config) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	// Basic CORS
	// for more ideas, see: https://developer.github.com/v3/#cross-origin-resource-sharing
	r.Use(cors.Handler(cors.Options{
		// AllowedOrigins:   []string{"https://foo.com"}, // Use this to allow specific origin hosts
		AllowedOrigins: []string{"https://*", "http://*"},
		// AllowOriginFunc:  func(r *http.Request, origin string) bool { return true },
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300, // Maximum value not ignored by any of major browsers
	}))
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
	searchTerm := r.URL.Query().Get("query")

	def, err := c.DB.SearchDefinitions(r.Context(), searchTerm+"%")
	if err != nil {
		return err
	}
	if def == nil {
		def = []generated.Definition{}
	}
	err = json.NewEncoder(w).Encode(def)
	if err != nil {
		return err
	}
	return nil
}
