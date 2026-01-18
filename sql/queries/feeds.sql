-- name: CreateFeed :one
insert into
  feeds (id, url, name, user_id)
  values ($1, $2, $3, $4)
returning *;
--

-- name: GetFeeds :many
select
  f.url,
  f.name as feed_name,
  u.name as user_name
from 
  feeds f
  left join users u
  on f.user_id = u.id;
--

-- name: GetFeedById :one
select * from 
  feeds f
where f.id = $1;
--

-- name: GetFeedByUrl :one
select * from 
  feeds f
where f.url = $1;
--

-- name: MarkUpdated :exec
update
    feeds f
set
    last_fetched_at = (select current_timestamp),
    updated_at = (select current_timestamp)
where
    f.id = $1;
--
