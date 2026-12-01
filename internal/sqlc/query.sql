-- name: CreateUser :one

INSERT INTO users ("id", "first_name", "last_name", "biography")
VALUES (?, ?, ?, ?)
RETURNING id;

-- name: GetUserById :one

SELECT * FROM users WHERE id = ?; 

-- name: GetAllUsers :many

SELECT * FROM users;

-- name: UpdateUser :one

UPDATE users SET first_name = ?, last_name = ?, biography = ? WHERE id = ? RETURNING id;

-- name: DeleteUser :exec

DELETE FROM users WHERE id = ?;