-- name: GetDefinition :one
SELECT * FROM definitions WHERE id = ?;

-- name: AddDefinition :one
INSERT INTO definitions (word, definition) VALUES (?, ?) RETURNING *;


-- name: SearchDefinitions :many
SELECT * FROM definitions WHERE word like ?;