package models

import (
	"context"
	"database/sql"

	_ "embed"

	"github.com/thehowl/opendictionary/models/generated"
	_ "modernc.org/sqlite"
)

type DB struct {
	db *sql.DB
	*generated.Queries
}

//go:embed schema.sql
var schema string

func Open(filename string) (*DB, error) {
	db, err := sql.Open("sqlite", filename)
	db.SetMaxOpenConns(1) // modernc.org/sqlite only supports 1 conn
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(schema)
	if err != nil {
		return nil, err
	}

	ret := &DB{
		db:      db,
		Queries: generated.New(db),
	}

	_, err = ret.AddDefinition(context.Background(), generated.AddDefinitionParams{
		Word:       "ciao",
		Definition: "1234",
	})
	if err != nil {
		panic(err)
	}

	return ret, nil
}

func (db *DB) Close() error {
	return db.db.Close()
}

//go:generate go run github.com/sqlc-dev/sqlc/cmd/sqlc generate
