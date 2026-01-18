-- name: AddToFollowingTable :one
with inserted_feed_follow as (
  insert into feed_follow (id, created_at, updated_at, user_id, feed_id)
  values ($1, $2, $3, $4, $5)
  returning *
)

select
  inserted_feed_follow.*,
  feeds.name as feed_name,
  users.name as user_name
from
  inserted_feed_follow
  inner join feeds on inserted_feed_follow.feed_id = feeds.id
  inner join users on inserted_feed_follow.user_id = users.id;
--

-- name: GetFollowingByUserName :many
select
  feed_follow.*,
  feeds.name as feed_name,
  users.name as user_name
from
  feed_follow
  inner join feeds on feed_follow.feed_id = feeds.id
  inner join users on feed_follow.user_id = users.id
where
  users.name = $1
order by
  last_fetched_at nulls first;
--

-- name: Unfollow :exec
delete from 
  feed_follow
where
  feed_id = $1
  and user_id = $2;
--
