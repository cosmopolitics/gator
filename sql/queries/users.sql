-- name: CreateUser :one
insert into
  users (id, created_at, updated_at, name)
  values ($1, $2, $3, $4)
returning *;
--

-- name: GetNames :many
select 
  name
from 
  users;
--

-- name: GetsIDbyName :one
select id from 
  users
where 
  name = $1;
--

-- name: FullDBReset :exec
delete from users;
--

-- name: GetUser :one
select * from 
  users
where 
  name = $1;
--
