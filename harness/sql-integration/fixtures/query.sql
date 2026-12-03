-- name: CreateOrder :exec
INSERT INTO fixture_orders (id,amount) VALUES (?,?);
-- name: GetOrder :one
SELECT id,amount FROM fixture_orders WHERE id=?;
