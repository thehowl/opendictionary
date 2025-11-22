-- name: GetDefinition :one
SELECT * FROM definitions WHERE id = ?;

-- name: AddDefinition :one
INSERT INTO definitions (word, definition) VALUES (?, ?) RETURNING *;
