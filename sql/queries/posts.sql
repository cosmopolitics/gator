-- name: CreatePost :exec
insert into 
  posts (
    id,
    url,
    feed_id,
    title,
    description,
    published_at,
    created_at,
    updated_at
  ) 
values (
  $1, $2, $3, $4, $5, $6, 
  (select current_timestamp), 
  (select current_timestamp)
)
on conflict (url) do nothing;
--

-- name: GetUsersPosts :many
select posts.* from
  posts
  inner join 
    feed_follow on posts.feed_id = feed_follow.feed_id
where 
  feed_follow.user_id = $1
order by 
  posts.published_at 
limit coalesce($2, 3);
--
