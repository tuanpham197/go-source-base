-- name: GetProjectById :one
SELECT * FROM projects WHERE id = ?;

-- name: GetProjects :many
SELECT * FROM projects;
