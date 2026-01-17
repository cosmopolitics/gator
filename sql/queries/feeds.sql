-- name: CreateFeed :one
insert into 
  feeds (id, url, name, user_id)
  values ($1, $2, $3, $4) 
  returning *;

-- name: GetFeeds :many
select 
  f.url, 
  f.name as feed_name, 
  u.name as user_name
  from feeds f
    left join users u
    on f.user_id = u.id;
--


-- name: GetFeedByUrl :one
select f.id, f.url, f.name
  from feeds f
  where f.url = $1;
--

-- name: GetFeedByName :one
select f.id, f.url, f.name
  from feeds f
  where f.name = $1;
--
